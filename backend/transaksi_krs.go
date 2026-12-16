package main

// transaksi_krs.go – FITUR TRANSAKSI: "Submit KRS"
//
// Mahasiswa memilih beberapa mata kuliah sekaligus (keranjang), lalu submit satu kali.
// Semua langkah di bawah dijalankan dalam SATU transaksi database
// (BEGIN ... COMMIT / ROLLBACK), dan mengubah LEBIH DARI SATU TABEL:
//   1. krs_mahasiswa -> INSERT beberapa baris KRS (status 'menunggu')
//   2. audit_log     -> INSERT catatan siapa, kapan, dan apa yang diajukan
//
// Jika satu langkah gagal (mata kuliah tidak ada, sudah diambil, SKS > 24, error DB),
// SEMUA perubahan dibatalkan (ROLLBACK) sehingga data tetap konsisten.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
)

const (
	maksSKSPerSemester = 24
	maksMKPerSubmit    = 10
)

type SubmitKRSRequest struct {
	TingkatSemester int   `json:"tingkat_semester"`
	IDMatakuliah    []int `json:"id_matakuliah"`
}

// errBisnis = penolakan karena aturan (bukan error server); pesannya aman ditampilkan ke user.
type errBisnis struct{ pesan string }

func (e errBisnis) Error() string { return e.pesan }

func registerTransaksiKRSRoutes(mux *http.ServeMux, db *sql.DB) {
	mux.HandleFunc("POST /api/mahasiswa/krs/submit", func(w http.ResponseWriter, r *http.Request) {
		if !requireRole(w, r, "mahasiswa") {
			return
		}
		claims, err := ambilClaims(r)
		if err != nil || claims.RefID <= 0 {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "silakan login ulang"})
			return
		}
		idMhs := claims.RefID // identitas mahasiswa dari token, bukan dari body

		var req SubmitKRSRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "format JSON tidak valid"})
			return
		}

		// ---------- Validasi input ----------
		if req.TingkatSemester < 1 || req.TingkatSemester > 14 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "tingkat semester harus antara 1 sampai 14"})
			return
		}
		if len(req.IDMatakuliah) == 0 || len(req.IDMatakuliah) > maksMKPerSubmit {
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": fmt.Sprintf("pilih 1 sampai %d mata kuliah", maksMKPerSubmit),
			})
			return
		}
		unik := map[int]bool{}
		for _, id := range req.IDMatakuliah {
			if id <= 0 || unik[id] {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "daftar mata kuliah tidak valid atau ada yang ganda"})
				return
			}
			unik[id] = true
		}

		// ---------- Jalankan transaksi (dicoba ulang bila deadlock / lock timeout) ----------
		var hasil map[string]any
		for percobaan := 1; percobaan <= 3; percobaan++ {
			hasil, err = jalankanSubmitKRS(r.Context(), db, idMhs, claims.Username, req)
			if !errorBisaDiulang(err) {
				break
			}
			time.Sleep(time.Duration(percobaan*50) * time.Millisecond)
		}

		var eb errBisnis
		switch {
		case err == nil:
			writeJSON(w, http.StatusCreated, hasil)
		case errors.As(err, &eb):
			writeJSON(w, http.StatusConflict, map[string]string{"error": eb.pesan})
		default:
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal menyimpan KRS, silakan coba lagi"})
		}
	})
}

// jalankanSubmitKRS berisi seluruh isi transaksi.
func jalankanSubmitKRS(ctx context.Context, db *sql.DB, idMhs int, username string, req SubmitKRSRequest) (map[string]any, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	tx, err := db.BeginTx(ctx, nil) // BEGIN
	if err != nil {
		return nil, err
	}
	defer tx.Rollback() // otomatis ROLLBACK jika belum COMMIT

	// 1) Kunci baris mahasiswa ini (FOR UPDATE) supaya dua submit bersamaan
	//    dari mahasiswa yang sama diproses bergantian, tidak saling tumpang tindih.
	var nama string
	if err := tx.QueryRowContext(ctx,
		`SELECT nama_lengkap FROM mahasiswa WHERE id_mahasiswa = ? FOR UPDATE`, idMhs,
	).Scan(&nama); err != nil {
		if err == sql.ErrNoRows {
			return nil, errBisnis{"data mahasiswa tidak ditemukan"}
		}
		return nil, err
	}

	// Placeholder "?, ?, ?" sesuai jumlah mata kuliah
	ph := strings.TrimSuffix(strings.Repeat("?,", len(req.IDMatakuliah)), ",")
	argsMK := make([]any, len(req.IDMatakuliah))
	for i, id := range req.IDMatakuliah {
		argsMK[i] = id
	}

	// 2) Pastikan semua mata kuliah ada, ambil nama & SKS-nya
	rows, err := tx.QueryContext(ctx,
		`SELECT id_matakuliah, nama_matakuliah, jumlah_sks FROM matakuliah WHERE id_matakuliah IN (`+ph+`)`,
		argsMK...)
	if err != nil {
		return nil, err
	}
	type mkInfo struct {
		nama string
		sks  int
	}
	daftarMK := map[int]mkInfo{}
	sksBaru := 0
	for rows.Next() {
		var id, sks int
		var namaMK string
		if err := rows.Scan(&id, &namaMK, &sks); err != nil {
			rows.Close()
			return nil, err
		}
		daftarMK[id] = mkInfo{namaMK, sks}
		sksBaru += sks
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(daftarMK) != len(req.IDMatakuliah) {
		return nil, errBisnis{"ada mata kuliah yang tidak ditemukan"}
	}

	// 3) Tolak jika mata kuliah sudah pernah diajukan/disetujui di semester yang sama
	args := append([]any{idMhs, req.TingkatSemester}, argsMK...)
	rows, err = tx.QueryContext(ctx, `
		SELECT k.id_matakuliah
		FROM krs_mahasiswa k
		WHERE k.id_mahasiswa = ? AND k.tingkat_semester = ?
		  AND k.status_persetujuan IN ('menunggu','disetujui')
		  AND k.id_matakuliah IN (`+ph+`)`, args...)
	if err != nil {
		return nil, err
	}
	var sudahDiambil []string
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		sudahDiambil = append(sudahDiambil, daftarMK[id].nama)
	}
	rows.Close()
	if len(sudahDiambil) > 0 {
		return nil, errBisnis{"mata kuliah sudah ada di KRS semester ini: " + strings.Join(sudahDiambil, ", ")}
	}

	// 4) Cek batas SKS: SKS yang sudah diambil + SKS baru <= 24
	var sksLama int
	if err := tx.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(m.jumlah_sks), 0)
		FROM krs_mahasiswa k
		JOIN matakuliah m ON m.id_matakuliah = k.id_matakuliah
		WHERE k.id_mahasiswa = ? AND k.tingkat_semester = ?
		  AND k.status_persetujuan IN ('menunggu','disetujui')`,
		idMhs, req.TingkatSemester,
	).Scan(&sksLama); err != nil {
		return nil, err
	}
	if sksLama+sksBaru > maksSKSPerSemester {
		return nil, errBisnis{fmt.Sprintf(
			"total SKS melebihi batas %d (sudah diambil %d SKS + diajukan %d SKS = %d SKS)",
			maksSKSPerSemester, sksLama, sksBaru, sksLama+sksBaru)}
	}

	// 5) TABEL 1: INSERT semua baris KRS sekaligus
	nilai := strings.TrimSuffix(strings.Repeat("(?, ?, ?, 'menunggu', NOW()),", len(req.IDMatakuliah)), ",")
	argsInsert := make([]any, 0, len(req.IDMatakuliah)*3)
	namaDiajukan := make([]string, 0, len(req.IDMatakuliah))
	for _, id := range req.IDMatakuliah {
		argsInsert = append(argsInsert, idMhs, id, req.TingkatSemester)
		namaDiajukan = append(namaDiajukan, daftarMK[id].nama)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO krs_mahasiswa (id_mahasiswa, id_matakuliah, tingkat_semester, status_persetujuan, tanggal_submit)
		VALUES `+nilai, argsInsert...); err != nil {
		return nil, err
	}

	// 6) TABEL 2: INSERT catatan ke audit_log
	dataAudit, _ := json.Marshal(map[string]any{
		"tingkat_semester": req.TingkatSemester,
		"mata_kuliah":      namaDiajukan,
		"total_sks_baru":   sksBaru,
	})
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO audit_log (pelaku, tabel, aksi, keterangan, data)
		VALUES (?, 'krs_mahasiswa', 'INSERT', ?, ?)`,
		username,
		fmt.Sprintf("Submit KRS semester %d: %d mata kuliah, %d SKS", req.TingkatSemester, len(req.IDMatakuliah), sksBaru),
		string(dataAudit),
	); err != nil {
		return nil, err
	}

	// 7) COMMIT: semua perubahan disimpan bersamaan
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return map[string]any{
		"message": fmt.Sprintf("KRS berhasil diajukan: %d mata kuliah (%d SKS). Menunggu persetujuan admin.",
			len(req.IDMatakuliah), sksBaru),
		"mata_kuliah":      namaDiajukan,
		"total_sks_baru":   sksBaru,
		"total_sks_semua":  sksLama + sksBaru,
		"tingkat_semester": req.TingkatSemester,
	}, nil
}

// errorBisaDiulang: deadlock (1213) atau lock wait timeout (1205) boleh dicoba ulang.
func errorBisaDiulang(err error) bool {
	var me *mysql.MySQLError
	if errors.As(err, &me) {
		return me.Number == 1213 || me.Number == 1205
	}
	return false
}
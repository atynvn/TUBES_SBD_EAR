package handler

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"backend/internal/database"
	"backend/internal/httpx"
	"backend/internal/middleware"
)

// ======================= Slide 5: Pilih Prodi =======================

// GET /api/dosen/prodi  -> semua prodi + tanda prodi yang dipilih dosen
func (a *App) dsnDaftarProdi(w http.ResponseWriter, r *http.Request) {
	c := middleware.ClaimsFrom(r)
	rows, err := a.db.Query(`SELECT pr.id_prodi, pr.nama_prodi, dp.id_dp IS NOT NULL
		FROM prodi pr LEFT JOIN dosen_prodi dp ON dp.id_prodi = pr.id_prodi AND dp.id_dosen = ?
		ORDER BY pr.id_prodi`, c.IDProfil)
	if err != nil {
		httpx.ServerError(w, err)
		return
	}
	defer rows.Close()
	type item struct {
		ID      int    `json:"id_prodi"`
		Nama    string `json:"nama_prodi"`
		Dipilih bool   `json:"dipilih"`
	}
	data := []item{}
	for rows.Next() {
		var it item
		if err := rows.Scan(&it.ID, &it.Nama, &it.Dipilih); err != nil {
			httpx.ServerError(w, err)
			return
		}
		data = append(data, it)
	}
	if err := rows.Err(); err != nil {
		httpx.ServerError(w, err)
		return
	}
	httpx.JSON(w, 200, data)
}

// PUT /api/dosen/prodi/{id}  -> tandai prodi
func (a *App) dsnPilihProdi(w http.ResponseWriter, r *http.Request) {
	c := middleware.ClaimsFrom(r)
	id, ok := httpx.PathID(r, "id")
	if !ok {
		httpx.Error(w, 400, "id prodi tidak valid")
		return
	}
	_, err := a.db.Exec(`INSERT IGNORE INTO dosen_prodi (id_dosen, id_prodi) VALUES (?, ?)`, c.IDProfil, id)
	if err != nil {
		if database.MySQLCode(err) == 1452 {
			httpx.Error(w, 404, "prodi tidak ditemukan")
			return
		}
		httpx.ServerError(w, err)
		return
	}
	httpx.JSON(w, 200, map[string]string{"pesan": "prodi ditandai"})
}

// DELETE /api/dosen/prodi/{id}  -> hapus tanda prodi
func (a *App) dsnLepasProdi(w http.ResponseWriter, r *http.Request) {
	c := middleware.ClaimsFrom(r)
	id, ok := httpx.PathID(r, "id")
	if !ok {
		httpx.Error(w, 400, "id prodi tidak valid")
		return
	}
	if _, err := a.db.Exec(`DELETE FROM dosen_prodi WHERE id_dosen = ? AND id_prodi = ?`, c.IDProfil, id); err != nil {
		httpx.ServerError(w, err)
		return
	}
	httpx.JSON(w, 200, map[string]string{"pesan": "tanda prodi dihapus"})
}

// ======================= Slide 6: Pilih Mata Kuliah =======================

// GET /api/dosen/kelas?page=  -> kelas periode aktif di prodi pilihan dosen
func (a *App) dsnDaftarKelas(w http.ResponseWriter, r *http.Request) {
	c := middleware.ClaimsFrom(r)
	p, err := database.PeriodeAktif(a.db)
	if err != nil {
		httpx.ServerError(w, err)
		return
	}
	var jumlahProdi int
	if err := a.db.QueryRow(`SELECT COUNT(*) FROM dosen_prodi WHERE id_dosen = ?`, c.IDProfil).Scan(&jumlahProdi); err != nil {
		httpx.ServerError(w, err)
		return
	}
	pg := httpx.GetPager(r, 10)
	from := ` FROM dosen_pengampu_mk p
		JOIN dosen_prodi dp ON dp.id_prodi = p.id_prodi AND dp.id_dosen = ?
		JOIN matakuliah mk ON mk.id_matakuliah = p.id_matakuliah
		JOIN prodi pr ON pr.id_prodi = p.id_prodi
		JOIN dosen d ON d.id_dosen = p.id_dosen
		WHERE p.id_periode = ?`
	args := []any{c.IDProfil, p.ID}
	var total int
	if err := a.db.QueryRow("SELECT COUNT(*)"+from, args...).Scan(&total); err != nil {
		httpx.ServerError(w, err)
		return
	}
	rows, err := a.db.Query(`SELECT p.id_pengampu, p.kode_kls, mk.nama_matakuliah, mk.jumlah_sks, pr.nama_prodi,
			p.kuota, d.nama_lengkap, p.id_dosen = ?`+from+
		` ORDER BY (p.id_dosen = ?) DESC, mk.nama_matakuliah, p.kode_kls LIMIT ? OFFSET ?`,
		append([]any{c.IDProfil}, append(args, c.IDProfil, pg.Size, pg.Offset())...)...)
	if err != nil {
		httpx.ServerError(w, err)
		return
	}
	defer rows.Close()
	type item struct {
		IDPengampu int64  `json:"id_pengampu"`
		KodeKelas  string `json:"kode_kelas"`
		MataKuliah string `json:"mata_kuliah"`
		SKS        int    `json:"sks"`
		Prodi      string `json:"prodi"`
		Kuota      int    `json:"kuota"`
		Pengampu   string `json:"pengampu"`
		Aksi       string `json:"aksi"` // "lepas" bila saya pengampunya, "ampu" bila bukan
	}
	data := []item{}
	for rows.Next() {
		var it item
		var milikSaya bool
		if err := rows.Scan(&it.IDPengampu, &it.KodeKelas, &it.MataKuliah, &it.SKS, &it.Prodi, &it.Kuota,
			&it.Pengampu, &milikSaya); err != nil {
			httpx.ServerError(w, err)
			return
		}
		it.Aksi = "ampu"
		if milikSaya {
			it.Aksi = "lepas"
		}
		data = append(data, it)
	}
	if err := rows.Err(); err != nil {
		httpx.ServerError(w, err)
		return
	}
	httpx.JSON(w, 200, map[string]any{"periode": p, "jumlah_prodi": jumlahProdi, "kelas": httpx.NewPage(data, pg, total)})
}

// POST /api/dosen/kelas/{id}/ampu  -> dosen mengambil alih kelas (tercatat di log_audit)
func (a *App) dsnAmpu(w http.ResponseWriter, r *http.Request) {
	c := middleware.ClaimsFrom(r)
	id, ok := httpx.PathID(r, "id")
	if !ok {
		httpx.Error(w, 400, "id kelas tidak valid")
		return
	}
	tx, err := a.db.BeginTx(r.Context(), nil)
	if err != nil {
		httpx.ServerError(w, err)
		return
	}
	defer tx.Rollback()
	p, err := database.PeriodeAktif(tx)
	if err != nil {
		httpx.ServerError(w, err)
		return
	}
	var lama int64
	var idPeriode int
	var prodiDipilih bool
	err = tx.QueryRow(`SELECT p.id_dosen, p.id_periode,
			EXISTS(SELECT 1 FROM dosen_prodi dp WHERE dp.id_dosen = ? AND dp.id_prodi = p.id_prodi)
		FROM dosen_pengampu_mk p WHERE p.id_pengampu = ? FOR UPDATE`, c.IDProfil, id).Scan(&lama, &idPeriode, &prodiDipilih)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.Error(w, 404, "kelas tidak ditemukan")
		return
	} else if err != nil {
		httpx.ServerError(w, err)
		return
	}
	switch {
	case idPeriode != p.ID:
		httpx.Error(w, 400, "hanya kelas periode aktif yang bisa diampu")
		return
	case !prodiDipilih:
		httpx.Error(w, 403, "tandai dulu prodi kelas ini di halaman Pilih Prodi")
		return
	case lama == c.IDProfil:
		httpx.Error(w, 409, "Anda sudah mengampu kelas ini")
		return
	}
	if _, err := tx.Exec(`UPDATE dosen_pengampu_mk SET id_dosen = ? WHERE id_pengampu = ?`, c.IDProfil, id); err != nil {
		httpx.ServerError(w, err)
		return
	}
	if err := database.InsertLog(tx, "dosen_pengampu_mk", "UPDATE", c.IDUser,
		map[string]any{"id_pengampu": id, "id_dosen": lama},
		map[string]any{"id_pengampu": id, "id_dosen": c.IDProfil}); err != nil {
		httpx.ServerError(w, err)
		return
	}
	if err := tx.Commit(); err != nil {
		httpx.ServerError(w, err)
		return
	}
	httpx.JSON(w, 200, map[string]string{"pesan": "kelas berhasil diampu"})
}

// POST /api/dosen/kelas/{id}/lepas
// Kolom id_dosen wajib terisi (NOT NULL), jadi kelas dikembalikan ke pengampu
// sebelumnya yang tercatat di log_audit. Bila tidak ada, kelas tidak bisa dilepas.
func (a *App) dsnLepas(w http.ResponseWriter, r *http.Request) {
	c := middleware.ClaimsFrom(r)
	id, ok := httpx.PathID(r, "id")
	if !ok {
		httpx.Error(w, 400, "id kelas tidak valid")
		return
	}
	tx, err := a.db.BeginTx(r.Context(), nil)
	if err != nil {
		httpx.ServerError(w, err)
		return
	}
	defer tx.Rollback()
	var sekarang int64
	err = tx.QueryRow(`SELECT id_dosen FROM dosen_pengampu_mk WHERE id_pengampu = ? FOR UPDATE`, id).Scan(&sekarang)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.Error(w, 404, "kelas tidak ditemukan")
		return
	} else if err != nil {
		httpx.ServerError(w, err)
		return
	}
	if sekarang != c.IDProfil {
		httpx.Error(w, 403, "Anda bukan pengampu kelas ini")
		return
	}
	var sebelumnya int64
	err = tx.QueryRow(`SELECT CAST(JSON_EXTRACT(data_sebelum, '$.id_dosen') AS UNSIGNED) FROM log_audit
		WHERE nama_tabel = 'dosen_pengampu_mk'
		  AND JSON_EXTRACT(data_sesudah, '$.id_pengampu') = ?
		  AND JSON_EXTRACT(data_sesudah, '$.id_dosen') = ?
		ORDER BY id_log DESC LIMIT 1`, id, c.IDProfil).Scan(&sebelumnya)
	if errors.Is(err, sql.ErrNoRows) || sebelumnya == 0 || sebelumnya == c.IDProfil {
		httpx.Error(w, 409, "kelas ini tidak bisa dilepas karena tidak ada pengampu pengganti")
		return
	} else if err != nil {
		httpx.ServerError(w, err)
		return
	}
	if _, err := tx.Exec(`UPDATE dosen_pengampu_mk SET id_dosen = ? WHERE id_pengampu = ?`, sebelumnya, id); err != nil {
		httpx.ServerError(w, err)
		return
	}
	if err := database.InsertLog(tx, "dosen_pengampu_mk", "UPDATE", c.IDUser,
		map[string]any{"id_pengampu": id, "id_dosen": c.IDProfil},
		map[string]any{"id_pengampu": id, "id_dosen": sebelumnya}); err != nil {
		httpx.ServerError(w, err)
		return
	}
	if err := tx.Commit(); err != nil {
		httpx.ServerError(w, err)
		return
	}
	httpx.JSON(w, 200, map[string]any{"pesan": "kelas dilepas dan dikembalikan ke pengampu sebelumnya"})
}

// ======================= Slide 7: Top 10 IPK =======================

// GET /api/dosen/top-ipk?prodi=ID  -> hanya nama, NIM, IPK
func (a *App) dsnTopIPK(w http.ResponseWriter, r *http.Request) {
	prodi, _ := strconv.Atoi(r.URL.Query().Get("prodi"))
	if prodi <= 0 {
		httpx.Error(w, 400, "pilih prodi dulu")
		return
	}
	rows, err := a.db.Query(`SELECT nama_lengkap, nim, ipk FROM mahasiswa
		WHERE id_prodi = ? ORDER BY ipk DESC, nim LIMIT 10`, prodi)
	if err != nil {
		httpx.ServerError(w, err)
		return
	}
	defer rows.Close()
	type item struct {
		Peringkat int     `json:"peringkat"`
		Nama      string  `json:"nama"`
		NIM       string  `json:"nim"`
		IPK       float64 `json:"ipk"`
	}
	data := []item{}
	for rows.Next() {
		it := item{Peringkat: len(data) + 1}
		if err := rows.Scan(&it.Nama, &it.NIM, &it.IPK); err != nil {
			httpx.ServerError(w, err)
			return
		}
		data = append(data, it)
	}
	if err := rows.Err(); err != nil {
		httpx.ServerError(w, err)
		return
	}
	httpx.JSON(w, 200, data)
}
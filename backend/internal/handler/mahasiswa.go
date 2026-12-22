package handler

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"backend/internal/database"
	"backend/internal/httpx"
	"backend/internal/middleware"
)

// ======================= Slide 2: Isi KRS =======================

type kelasItem struct {
	IDPengampu int64  `json:"id_pengampu"`
	KodeKelas  string `json:"kode_kelas"`
	MataKuliah string `json:"mata_kuliah"`
	SKS        int    `json:"sks"`
	Dosen      string `json:"dosen"`
	Prodi      string `json:"prodi"`
	Kuota      int    `json:"kuota"`
	SisaKuota  int    `json:"sisa_kuota"`
}

// GET /api/mahasiswa/kelas?q=&prodi=&page=
// Daftar kelas periode aktif, cari mata kuliah / kode kelas / dosen, filter prodi.
func (a *App) mhsDaftarKelas(w http.ResponseWriter, r *http.Request) {
	p, err := database.PeriodeAktif(a.db)
	if err != nil {
		httpx.ServerError(w, err)
		return
	}
	pg := httpx.GetPager(r, 8)
	var wb httpx.Where
	wb.Add("p.id_periode = ?", p.ID)
	if prodi, _ := strconv.Atoi(r.URL.Query().Get("prodi")); prodi > 0 {
		wb.Add("p.id_prodi = ?", prodi)
	}
	if q := strings.TrimSpace(r.URL.Query().Get("q")); q != "" {
		like := "%" + httpx.LikeEscape(q) + "%"
		wb.Add("(mk.nama_matakuliah LIKE ? OR p.kode_kls LIKE ? OR d.nama_lengkap LIKE ?)", like, like, like)
	}
	from := ` FROM dosen_pengampu_mk p
		JOIN matakuliah mk ON mk.id_matakuliah = p.id_matakuliah
		JOIN dosen d ON d.id_dosen = p.id_dosen
		JOIN prodi pr ON pr.id_prodi = p.id_prodi` + wb.SQL()

	var total int
	if err := a.db.QueryRow("SELECT COUNT(*)"+from, wb.Args...).Scan(&total); err != nil {
		httpx.ServerError(w, err)
		return
	}
	rows, err := a.db.Query(`SELECT p.id_pengampu, p.kode_kls, mk.nama_matakuliah, mk.jumlah_sks, d.nama_lengkap,
			pr.nama_prodi, p.kuota,
			CAST(p.kuota AS SIGNED) - (SELECT COUNT(*) FROM detail_krs dk
			           WHERE dk.id_pengampu = p.id_pengampu AND dk.status_persetujuan <> 'ditolak')`+
		from+` ORDER BY mk.nama_matakuliah, p.kode_kls LIMIT ? OFFSET ?`,
		append(wb.Args, pg.Size, pg.Offset())...)
	if err != nil {
		httpx.ServerError(w, err)
		return
	}
	defer rows.Close()
	data := []kelasItem{}
	for rows.Next() {
		var k kelasItem
		if err := rows.Scan(&k.IDPengampu, &k.KodeKelas, &k.MataKuliah, &k.SKS, &k.Dosen, &k.Prodi,
			&k.Kuota, &k.SisaKuota); err != nil {
			httpx.ServerError(w, err)
			return
		}
		data = append(data, k)
	}
	if err := rows.Err(); err != nil {
		httpx.ServerError(w, err)
		return
	}
	httpx.JSON(w, 200, map[string]any{"periode": p, "kelas": httpx.NewPage(data, pg, total)})
}

type krsDetail struct {
	IDDetail          int64   `json:"id_detail"`
	KodeKelas         string  `json:"kode_kelas"`
	MataKuliah        string  `json:"mata_kuliah"`
	SKS               int     `json:"sks"`
	StatusPersetujuan string  `json:"status_persetujuan"`
	TanggalKeputusan  *string `json:"tanggal_keputusan"`
}

// GET /api/mahasiswa/krs  -> "KRS saya" periode aktif
func (a *App) mhsKRSSaya(w http.ResponseWriter, r *http.Request) {
	c := middleware.ClaimsFrom(r)
	p, err := database.PeriodeAktif(a.db)
	if err != nil {
		httpx.ServerError(w, err)
		return
	}
	res := map[string]any{"periode": p, "id_krs": nil, "status_pengajuan": nil, "tanggal_submit": nil,
		"total_sks": 0, "detail": []krsDetail{}}
	var (
		idKRS  int64
		status string
		submit sql.NullTime
	)
	err = a.db.QueryRow(`SELECT id_krs, status_pengajuan, tanggal_submit FROM krs
		WHERE id_mahasiswa = ? AND id_periode = ?`, c.IDProfil, p.ID).Scan(&idKRS, &status, &submit)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.JSON(w, 200, res)
		return
	} else if err != nil {
		httpx.ServerError(w, err)
		return
	}
	rows, err := a.db.Query(`SELECT dk.id_detail, p.kode_kls, mk.nama_matakuliah, mk.jumlah_sks,
			dk.status_persetujuan, DATE_FORMAT(dk.tanggal_keputusan, '%Y-%m-%d %H:%i')
		FROM detail_krs dk
		JOIN dosen_pengampu_mk p ON p.id_pengampu = dk.id_pengampu
		JOIN matakuliah mk ON mk.id_matakuliah = p.id_matakuliah
		WHERE dk.id_krs = ? ORDER BY dk.id_detail`, idKRS)
	if err != nil {
		httpx.ServerError(w, err)
		return
	}
	defer rows.Close()
	detail, total := []krsDetail{}, 0
	for rows.Next() {
		var d krsDetail
		if err := rows.Scan(&d.IDDetail, &d.KodeKelas, &d.MataKuliah, &d.SKS, &d.StatusPersetujuan,
			&d.TanggalKeputusan); err != nil {
			httpx.ServerError(w, err)
			return
		}
		if d.StatusPersetujuan != "ditolak" {
			total += d.SKS
		}
		detail = append(detail, d)
	}
	if err := rows.Err(); err != nil {
		httpx.ServerError(w, err)
		return
	}
	res["id_krs"], res["status_pengajuan"], res["total_sks"], res["detail"] = idKRS, status, total, detail
	if submit.Valid {
		res["tanggal_submit"] = submit.Time
	}
	httpx.JSON(w, 200, res)
}

const maksSKS = 24

type kirimKRSReq struct {
	Kelas []int64 `json:"kelas"` // daftar id_pengampu yang dicentang
}

// POST /api/mahasiswa/krs  -> tombol "Kirim KRS"
// FITUR TRANSAKSI MULTI-TABEL: krs + detail_krs + log_audit dalam satu transaksi.
func (a *App) mhsKirimKRS(w http.ResponseWriter, r *http.Request) {
	c := middleware.ClaimsFrom(r)
	var req kirimKRSReq
	if err := httpx.ReadJSON(r, &req); err != nil {
		httpx.Error(w, 400, err.Error())
		return
	}
	if len(req.Kelas) == 0 || len(req.Kelas) > 12 {
		httpx.Error(w, 400, "pilih 1 sampai 12 kelas")
		return
	}
	// urutkan agar penguncian baris selalu berurutan (mencegah deadlock)
	sort.Slice(req.Kelas, func(i, j int) bool { return req.Kelas[i] < req.Kelas[j] })

	// READ COMMITTED: setiap SELECT melihat data terbaru yang sudah di-commit transaksi lain.
	// Dipadukan dengan SELECT ... FOR UPDATE pada baris kelas, kuota tidak bisa terlampaui
	// walaupun banyak mahasiswa mengirim KRS bersamaan.
	tx, err := a.db.BeginTx(r.Context(), &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		httpx.ServerError(w, err)
		return
	}
	defer tx.Rollback() // tidak berpengaruh bila sudah COMMIT

	p, err := database.PeriodeAktif(tx)
	if err != nil {
		httpx.ServerError(w, err)
		return
	}

	// 1. Header KRS: ambil (dan kunci) atau buat baru
	var idKRS int64
	err = tx.QueryRow(`SELECT id_krs FROM krs WHERE id_mahasiswa = ? AND id_periode = ? FOR UPDATE`,
		c.IDProfil, p.ID).Scan(&idKRS)
	if errors.Is(err, sql.ErrNoRows) {
		res, err := tx.Exec(`INSERT INTO krs (status_pengajuan, id_mahasiswa, id_periode) VALUES ('draf', ?, ?)`,
			c.IDProfil, p.ID)
		if err != nil {
			httpx.ServerError(w, err)
			return
		}
		idKRS, _ = res.LastInsertId()
	} else if err != nil {
		httpx.ServerError(w, err)
		return
	}

	// 2. Mata kuliah dan SKS yang sudah ada di KRS ini (yang tidak ditolak)
	sudahMK := map[int64]bool{}
	totalSKS := 0
	rows, err := tx.Query(`SELECT p.id_matakuliah, mk.jumlah_sks FROM detail_krs dk
		JOIN dosen_pengampu_mk p ON p.id_pengampu = dk.id_pengampu
		JOIN matakuliah mk ON mk.id_matakuliah = p.id_matakuliah
		WHERE dk.id_krs = ? AND dk.status_persetujuan <> 'ditolak'`, idKRS)
	if err != nil {
		httpx.ServerError(w, err)
		return
	}
	for rows.Next() {
		var mk int64
		var sks int
		if err := rows.Scan(&mk, &sks); err != nil {
			rows.Close()
			httpx.ServerError(w, err)
			return
		}
		sudahMK[mk], totalSKS = true, totalSKS+sks
	}
	if err := rows.Err(); err != nil {
		httpx.ServerError(w, err)
		return
	}
	rows.Close()

	// 3. Kunci tiap kelas, cek periode, kuota, mata kuliah dobel, batas SKS
	for _, idP := range req.Kelas {
		var (
			idPeriode, kuota, sks, terisi int
			idMK                          int64
			kode, nama                    string
		)
		err := tx.QueryRow(`SELECT p.id_periode, p.kuota, p.id_matakuliah, mk.jumlah_sks, p.kode_kls, mk.nama_matakuliah
			FROM dosen_pengampu_mk p JOIN matakuliah mk ON mk.id_matakuliah = p.id_matakuliah
			WHERE p.id_pengampu = ? FOR UPDATE OF p`, idP).Scan(&idPeriode, &kuota, &idMK, &sks, &kode, &nama)
		if errors.Is(err, sql.ErrNoRows) {
			httpx.Error(w, 404, fmt.Sprintf("kelas %d tidak ditemukan", idP))
			return
		} else if err != nil {
			httpx.ServerError(w, err)
			return
		}
		if idPeriode != p.ID {
			httpx.Error(w, 400, fmt.Sprintf("kelas %s %s bukan kelas periode aktif", kode, nama))
			return
		}
		if sudahMK[idMK] {
			httpx.Error(w, 409, fmt.Sprintf("mata kuliah %s sudah ada di KRS", nama))
			return
		}
		if err := tx.QueryRow(`SELECT COUNT(*) FROM detail_krs WHERE id_pengampu = ? AND status_persetujuan <> 'ditolak'`,
			idP).Scan(&terisi); err != nil {
			httpx.ServerError(w, err)
			return
		}
		if terisi >= kuota {
			httpx.Error(w, 409, fmt.Sprintf("kuota kelas %s %s sudah penuh", kode, nama))
			return
		}
		totalSKS += sks
		if totalSKS > maksSKS {
			httpx.Error(w, 400, fmt.Sprintf("total SKS melebihi batas %d", maksSKS))
			return
		}
		sudahMK[idMK] = true
		if _, err := tx.Exec(`INSERT INTO detail_krs (status_persetujuan, id_krs, id_pengampu) VALUES ('menunggu', ?, ?)`,
			idKRS, idP); err != nil {
			if database.MySQLCode(err) == 1062 {
				httpx.Error(w, 409, fmt.Sprintf("kelas %s sudah ada di KRS", kode))
				return
			}
			httpx.ServerError(w, err)
			return
		}
	}

	// 4. Header menjadi 'diajukan'
	if _, err := tx.Exec(`UPDATE krs SET status_pengajuan = 'diajukan', tanggal_submit = NOW() WHERE id_krs = ?`,
		idKRS); err != nil {
		httpx.ServerError(w, err)
		return
	}
	// 5. Log audit
	if err := database.InsertLog(tx, "krs", "UPDATE", c.IDUser, nil,
		map[string]any{"id_krs": idKRS, "status_pengajuan": "diajukan", "kelas_baru": req.Kelas}); err != nil {
		httpx.ServerError(w, err)
		return
	}
	if err := tx.Commit(); err != nil {
		httpx.ServerError(w, err)
		return
	}
	httpx.JSON(w, 201, map[string]any{"pesan": "KRS terkirim, menunggu persetujuan admin",
		"id_krs": idKRS, "jumlah_kelas": len(req.Kelas), "total_sks": totalSKS})
}

// ======================= Slide 3: Pembayaran BPP =======================

func (a *App) prodiMahasiswa(id int64) (int, error) {
	var prodi int
	err := a.db.QueryRow(`SELECT id_prodi FROM mahasiswa WHERE id_mahasiswa = ?`, id).Scan(&prodi)
	return prodi, err
}

// GET /api/mahasiswa/tagihan?periode=ID  -> isi kotak "Total BPP"
func (a *App) mhsTagihan(w http.ResponseWriter, r *http.Request) {
	c := middleware.ClaimsFrom(r)
	idPeriode, _ := strconv.Atoi(r.URL.Query().Get("periode"))
	if idPeriode == 0 {
		p, err := database.PeriodeAktif(a.db)
		if err != nil {
			httpx.ServerError(w, err)
			return
		}
		idPeriode = p.ID
	}
	prodi, err := a.prodiMahasiswa(c.IDProfil)
	if err != nil {
		httpx.ServerError(w, err)
		return
	}
	var dibayar float64
	if err := a.db.QueryRow(`SELECT COALESCE(SUM(total_harga), 0) FROM pembayaran_bpp
		WHERE id_mahasiswa = ? AND id_periode = ? AND status_pembayaran IN ('ditunda', 'lunas')`,
		c.IDProfil, idPeriode).Scan(&dibayar); err != nil {
		httpx.ServerError(w, err)
		return
	}
	tarif, err := a.tarifBPP(prodi)
	if err != nil {
		httpx.ServerError(w, err)
		return
	}
	sisa := tarif - dibayar
	if sisa < 0 {
		sisa = 0
	}
	httpx.JSON(w, 200, map[string]any{"id_periode": idPeriode, "tarif_bpp": tarif,
		"sudah_dibayar_atau_diproses": dibayar, "sisa_tagihan": sisa})
}

type bayarReq struct {
	IDPeriode  int     `json:"id_periode"`
	TotalHarga float64 `json:"total_harga"`
	Metode     string  `json:"metode"` // belum ada kolomnya di ERD; diterima tetapi tidak disimpan
}

// POST /api/mahasiswa/pembayaran  -> tombol "Bayar BPP" (status awal: ditunda)
func (a *App) mhsBayar(w http.ResponseWriter, r *http.Request) {
	c := middleware.ClaimsFrom(r)
	var req bayarReq
	if err := httpx.ReadJSON(r, &req); err != nil {
		httpx.Error(w, 400, err.Error())
		return
	}
	if req.IDPeriode <= 0 || req.TotalHarga <= 0 {
		httpx.Error(w, 400, "periode dan total wajib diisi")
		return
	}
	res, err := a.db.Exec(`INSERT INTO pembayaran_bpp (tanggal_bayar, status_pembayaran, total_harga, id_mahasiswa, id_periode)
		VALUES (NOW(), 'ditunda', ?, ?, ?)`, req.TotalHarga, c.IDProfil, req.IDPeriode)
	if err != nil {
		if database.MySQLCode(err) == 1452 {
			httpx.Error(w, 400, "periode tidak ditemukan")
			return
		}
		httpx.ServerError(w, err)
		return
	}
	id, _ := res.LastInsertId()
	httpx.JSON(w, 201, map[string]any{"pesan": "pembayaran dikirim, menunggu verifikasi admin", "id_bayar": id})
}

type bayarItem struct {
	IDBayar int64     `json:"id_bayar"`
	Tanggal time.Time `json:"tanggal"`
	Total   float64   `json:"total"`
	Status  string    `json:"status"`
	Periode string    `json:"periode"`
}

// GET /api/mahasiswa/pembayaran  -> tabel "Riwayat pembayaran"
func (a *App) mhsRiwayatBayar(w http.ResponseWriter, r *http.Request) {
	c := middleware.ClaimsFrom(r)
	rows, err := a.db.Query(`SELECT b.id_bayar, b.tanggal_bayar, b.total_harga, b.status_pembayaran,
			CONCAT(pa.tahun_akademik, ' ', pa.semester)
		FROM pembayaran_bpp b JOIN periode_akademik pa ON pa.id_periode = b.id_periode
		WHERE b.id_mahasiswa = ? ORDER BY b.tanggal_bayar DESC LIMIT 100`, c.IDProfil)
	if err != nil {
		httpx.ServerError(w, err)
		return
	}
	defer rows.Close()
	data := []bayarItem{}
	for rows.Next() {
		var b bayarItem
		if err := rows.Scan(&b.IDBayar, &b.Tanggal, &b.Total, &b.Status, &b.Periode); err != nil {
			httpx.ServerError(w, err)
			return
		}
		data = append(data, b)
	}
	if err := rows.Err(); err != nil {
		httpx.ServerError(w, err)
		return
	}
	httpx.JSON(w, 200, data)
}

// ======================= Slide 4: Laporan BPP (hanya lunas) =======================

// GET /api/mahasiswa/laporan-bpp
func (a *App) mhsLaporanBPP(w http.ResponseWriter, r *http.Request) {
	c := middleware.ClaimsFrom(r)
	rows, err := a.db.Query(`SELECT b.id_bayar, b.tanggal_bayar, b.total_harga, b.status_pembayaran,
			CONCAT(pa.tahun_akademik, ' ', pa.semester)
		FROM pembayaran_bpp b JOIN periode_akademik pa ON pa.id_periode = b.id_periode
		WHERE b.id_mahasiswa = ? AND b.status_pembayaran = 'lunas' ORDER BY b.tanggal_bayar DESC`, c.IDProfil)
	if err != nil {
		httpx.ServerError(w, err)
		return
	}
	defer rows.Close()
	data, totalLunas := []bayarItem{}, 0.0
	type bulanan struct {
		Bulan  string  `json:"bulan"`
		Jumlah int     `json:"jumlah"`
		Total  float64 `json:"total"`
	}
	perBulan := []*bulanan{}
	idx := map[string]*bulanan{}
	for rows.Next() {
		var b bayarItem
		if err := rows.Scan(&b.IDBayar, &b.Tanggal, &b.Total, &b.Status, &b.Periode); err != nil {
			httpx.ServerError(w, err)
			return
		}
		data = append(data, b)
		totalLunas += b.Total
		key := b.Tanggal.Format("2006-01")
		if idx[key] == nil {
			idx[key] = &bulanan{Bulan: key}
			perBulan = append(perBulan, idx[key])
		}
		idx[key].Jumlah++
		idx[key].Total += b.Total
	}
	if err := rows.Err(); err != nil {
		httpx.ServerError(w, err)
		return
	}
	httpx.JSON(w, 200, map[string]any{"data": data, "total_lunas": totalLunas, "per_bulan": perBulan})
}

// ======================= Halaman 3: Batalkan pembayaran (D pada CRUD pembayaran_bpp) =======================

// DELETE /api/mahasiswa/pembayaran/{id}
// Mahasiswa hanya bisa membatalkan pembayarannya sendiri yang masih "ditunda".
func (a *App) mhsBatalBayar(w http.ResponseWriter, r *http.Request) {
	c := middleware.ClaimsFrom(r)
	id, ok := httpx.PathID(r, "id")
	if !ok {
		httpx.Error(w, 400, "id tidak valid")
		return
	}
	tx, err := a.db.BeginTx(r.Context(), nil)
	if err != nil {
		httpx.ServerError(w, err)
		return
	}
	defer tx.Rollback()
	var status string
	var total float64
	var idPeriode int
	err = tx.QueryRow(`SELECT status_pembayaran, total_harga, id_periode FROM pembayaran_bpp
		WHERE id_bayar = ? AND id_mahasiswa = ? FOR UPDATE`, id, c.IDProfil).Scan(&status, &total, &idPeriode)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.Error(w, 404, "pembayaran tidak ditemukan")
		return
	} else if err != nil {
		httpx.ServerError(w, err)
		return
	}
	if status != "ditunda" {
		httpx.Error(w, 409, "hanya pembayaran berstatus ditunda yang bisa dibatalkan")
		return
	}
	if _, err := tx.Exec(`DELETE FROM pembayaran_bpp WHERE id_bayar = ?`, id); err != nil {
		httpx.ServerError(w, err)
		return
	}
	if err := database.InsertLog(tx, "pembayaran_bpp", "DELETE", c.IDUser,
		map[string]any{"id_bayar": id, "status": status, "total_harga": total, "id_periode": idPeriode}, nil); err != nil {
		httpx.ServerError(w, err)
		return
	}
	if err := tx.Commit(); err != nil {
		httpx.ServerError(w, err)
		return
	}
	httpx.JSON(w, 200, map[string]string{"pesan": "pembayaran dibatalkan"})
}
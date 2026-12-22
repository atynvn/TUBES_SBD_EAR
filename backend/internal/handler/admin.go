package handler

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"backend/internal/database"
	"backend/internal/httpx"
	"backend/internal/middleware"
)

// periodeParam: ?periode=ID, "semua", atau kosong (= periode aktif).
func isDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return s != ""
}

func (a *App) periodeParam(r *http.Request) (int, error) {
	v := r.URL.Query().Get("periode")
	if v == "semua" {
		return 0, nil
	}
	if id, err := strconv.Atoi(v); err == nil && id > 0 {
		return id, nil
	}
	p, err := database.PeriodeAktif(a.db)
	return p.ID, err
}

// ======================= Slide 8: Persetujuan KRS (tabel besar) =======================

// GET /api/admin/krs?q=&status=&periode=&page=
// Pencarian + filter + paginasi pada detail_krs (1 juta baris).
//
//	q angka  -> NIM berawalan q
//	q teks   -> nama mahasiswa ATAU nama mata kuliah mengandung q
//	periode  -> ID, "semua", atau kosong (= periode aktif)
func (a *App) admDaftarKRS(w http.ResponseWriter, r *http.Request) {
	idPeriode, err := a.periodeParam(r)
	if err != nil {
		httpx.ServerError(w, err)
		return
	}
	pg := httpx.GetPager(r, 8)
	status := r.URL.Query().Get("status")
	switch status {
	case "menunggu", "disetujui", "ditolak":
	case "", "semua":
		status = ""
	default:
		httpx.Error(w, 400, "status tidak dikenal")
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))

	// filterUmum menambahkan filter periode dan status ke satu cabang query.
	filterUmum := func(wb *httpx.Where) {
		if idPeriode > 0 {
			wb.Add("k.id_periode = ?", idPeriode)
		}
		if status != "" {
			wb.Add("dk.status_persetujuan = ?", status)
		}
	}

	// ids = subquery yang menghasilkan id_detail yang cocok. Setiap cabang memakai indeks
	// sendiri (OR antar tabel membuat MySQL tidak bisa memakai indeks).
	var ids string
	var args []any
	switch {
	case q == "":
		var wb httpx.Where
		filterUmum(&wb)
		switch {
		case idPeriode > 0:
			ids = "SELECT dk.id_detail FROM krs k STRAIGHT_JOIN detail_krs dk ON dk.id_krs = k.id_krs" + wb.SQL()
		default:
			ids = "SELECT dk.id_detail FROM detail_krs dk" + wb.SQL()
		}
		args = wb.Args
	case isDigits(q):
		var wb httpx.Where
		wb.Add("m.nim LIKE ?", httpx.LikeEscape(q)+"%")
		filterUmum(&wb)
		ids = `SELECT dk.id_detail FROM mahasiswa m
			JOIN krs k ON k.id_mahasiswa = m.id_mahasiswa
			JOIN detail_krs dk ON dk.id_krs = k.id_krs` + wb.SQL()
		args = wb.Args
	default:
		like := "%" + httpx.LikeEscape(q) + "%"
		var w1, w2 httpx.Where
		w1.Add("m.nama_lengkap LIKE ?", like)
		filterUmum(&w1)
		w2.Add("mk.nama_matakuliah LIKE ?", like)
		filterUmum(&w2)
		ids = `SELECT dk.id_detail FROM mahasiswa m
			JOIN krs k ON k.id_mahasiswa = m.id_mahasiswa
			JOIN detail_krs dk ON dk.id_krs = k.id_krs` + w1.SQL() + `
			UNION
			SELECT dk.id_detail FROM matakuliah mk
			JOIN dosen_pengampu_mk p ON p.id_matakuliah = mk.id_matakuliah
			JOIN detail_krs dk ON dk.id_pengampu = p.id_pengampu
			JOIN krs k ON k.id_krs = dk.id_krs` + w2.SQL()
		args = append(w1.Args, w2.Args...)
	}

	var total int
	if err := a.db.QueryRow("SELECT COUNT(*) FROM ("+ids+") x", args...).Scan(&total); err != nil {
		httpx.ServerError(w, err)
		return
	}
	rows, err := a.db.Query(`SELECT dk.id_detail, m.nama_lengkap, m.nim, mk.nama_matakuliah, p.kode_kls,
			dk.status_persetujuan, k.tanggal_submit
		FROM (SELECT x.id_detail FROM (`+ids+`) x ORDER BY x.id_detail DESC LIMIT ? OFFSET ?) hal
		JOIN detail_krs dk ON dk.id_detail = hal.id_detail
		JOIN krs k ON k.id_krs = dk.id_krs
		JOIN mahasiswa m ON m.id_mahasiswa = k.id_mahasiswa
		JOIN dosen_pengampu_mk p ON p.id_pengampu = dk.id_pengampu
		JOIN matakuliah mk ON mk.id_matakuliah = p.id_matakuliah
		ORDER BY dk.id_detail DESC`, append(args, pg.Size, pg.Offset())...)
	if err != nil {
		httpx.ServerError(w, err)
		return
	}
	defer rows.Close()
	type item struct {
		IDDetail   int64      `json:"id_detail"`
		Mahasiswa  string     `json:"mahasiswa"`
		NIM        string     `json:"nim"`
		MataKuliah string     `json:"mata_kuliah"`
		KodeKelas  string     `json:"kode_kelas"`
		Status     string     `json:"status"`
		Submit     *time.Time `json:"tanggal_submit"`
	}
	data := []item{}
	for rows.Next() {
		var it item
		var submit sql.NullTime
		if err := rows.Scan(&it.IDDetail, &it.Mahasiswa, &it.NIM, &it.MataKuliah, &it.KodeKelas, &it.Status, &submit); err != nil {
			httpx.ServerError(w, err)
			return
		}
		if submit.Valid {
			it.Submit = &submit.Time
		}
		data = append(data, it)
	}
	if err := rows.Err(); err != nil {
		httpx.ServerError(w, err)
		return
	}
	httpx.JSON(w, 200, httpx.NewPage(data, pg, total))
}

type statusReq struct {
	Status string `json:"status"`
}

// PATCH /api/admin/krs/{id}  {"status":"disetujui"|"ditolak"}  -> tombol Setujui / Tolak
// Transaksi: detail_krs + log_audit.
func (a *App) admPutuskanKRS(w http.ResponseWriter, r *http.Request) {
	c := middleware.ClaimsFrom(r)
	id, ok := httpx.PathID(r, "id")
	if !ok {
		httpx.Error(w, 400, "id tidak valid")
		return
	}
	var req statusReq
	if err := httpx.ReadJSON(r, &req); err != nil {
		httpx.Error(w, 400, err.Error())
		return
	}
	if req.Status != "disetujui" && req.Status != "ditolak" {
		httpx.Error(w, 400, "status harus disetujui atau ditolak")
		return
	}
	tx, err := a.db.BeginTx(r.Context(), nil)
	if err != nil {
		httpx.ServerError(w, err)
		return
	}
	defer tx.Rollback()
	var lama string
	err = tx.QueryRow(`SELECT status_persetujuan FROM detail_krs WHERE id_detail = ? FOR UPDATE`, id).Scan(&lama)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.Error(w, 404, "data KRS tidak ditemukan")
		return
	} else if err != nil {
		httpx.ServerError(w, err)
		return
	}
	if lama != "menunggu" {
		httpx.Error(w, 409, "kelas ini sudah "+lama)
		return
	}
	if _, err := tx.Exec(`UPDATE detail_krs SET status_persetujuan = ?, tanggal_keputusan = NOW() WHERE id_detail = ?`,
		req.Status, id); err != nil {
		httpx.ServerError(w, err)
		return
	}
	if err := database.InsertLog(tx, "detail_krs", "UPDATE", c.IDUser,
		map[string]any{"id_detail": id, "status_persetujuan": lama},
		map[string]any{"id_detail": id, "status_persetujuan": req.Status}); err != nil {
		httpx.ServerError(w, err)
		return
	}
	if err := tx.Commit(); err != nil {
		httpx.ServerError(w, err)
		return
	}
	httpx.JSON(w, 200, map[string]string{"pesan": "status KRS menjadi " + req.Status})
}

// ======================= Slide 9: Status Pembayaran =======================

// GET /api/admin/pembayaran?q=&status=&periode=&page=
func (a *App) admDaftarBayar(w http.ResponseWriter, r *http.Request) {
	idPeriode, err := a.periodeParam(r)
	if err != nil {
		httpx.ServerError(w, err)
		return
	}
	pg := httpx.GetPager(r, 8)
	var wb httpx.Where
	if idPeriode > 0 {
		wb.Add("b.id_periode = ?", idPeriode)
	}
	switch st := r.URL.Query().Get("status"); st {
	case "ditunda", "lunas", "gagal":
		wb.Add("b.status_pembayaran = ?", st)
	case "", "semua":
	default:
		httpx.Error(w, 400, "status tidak dikenal")
		return
	}
	if q := strings.TrimSpace(r.URL.Query().Get("q")); q != "" {
		e := httpx.LikeEscape(q)
		wb.Add("(m.nama_lengkap LIKE ? OR m.nim LIKE ?)", "%"+e+"%", e+"%")
	}
	from := ` FROM pembayaran_bpp b JOIN mahasiswa m ON m.id_mahasiswa = b.id_mahasiswa` + wb.SQL()
	var total int
	if err := a.db.QueryRow("SELECT COUNT(*)"+from, wb.Args...).Scan(&total); err != nil {
		httpx.ServerError(w, err)
		return
	}
	rows, err := a.db.Query(`SELECT b.id_bayar, m.nama_lengkap, m.nim, b.tanggal_bayar, b.total_harga, b.status_pembayaran`+
		from+` ORDER BY b.tanggal_bayar DESC, b.id_bayar DESC LIMIT ? OFFSET ?`, append(wb.Args, pg.Size, pg.Offset())...)
	if err != nil {
		httpx.ServerError(w, err)
		return
	}
	defer rows.Close()
	type item struct {
		IDBayar   int64     `json:"id_bayar"`
		Mahasiswa string    `json:"mahasiswa"`
		NIM       string    `json:"nim"`
		Tanggal   time.Time `json:"tanggal"`
		Total     float64   `json:"total"`
		Status    string    `json:"status"`
	}
	data := []item{}
	for rows.Next() {
		var it item
		if err := rows.Scan(&it.IDBayar, &it.Mahasiswa, &it.NIM, &it.Tanggal, &it.Total, &it.Status); err != nil {
			httpx.ServerError(w, err)
			return
		}
		data = append(data, it)
	}
	if err := rows.Err(); err != nil {
		httpx.ServerError(w, err)
		return
	}
	httpx.JSON(w, 200, httpx.NewPage(data, pg, total))
}

// PATCH /api/admin/pembayaran/{id}  {"status":"ditunda"|"lunas"|"gagal"}  -> dropdown "Ubah status"
func (a *App) admUbahBayar(w http.ResponseWriter, r *http.Request) {
	c := middleware.ClaimsFrom(r)
	id, ok := httpx.PathID(r, "id")
	if !ok {
		httpx.Error(w, 400, "id tidak valid")
		return
	}
	var req statusReq
	if err := httpx.ReadJSON(r, &req); err != nil {
		httpx.Error(w, 400, err.Error())
		return
	}
	if req.Status != "ditunda" && req.Status != "lunas" && req.Status != "gagal" {
		httpx.Error(w, 400, "status harus ditunda, lunas, atau gagal")
		return
	}
	tx, err := a.db.BeginTx(r.Context(), nil)
	if err != nil {
		httpx.ServerError(w, err)
		return
	}
	defer tx.Rollback()
	var lama string
	err = tx.QueryRow(`SELECT status_pembayaran FROM pembayaran_bpp WHERE id_bayar = ? FOR UPDATE`, id).Scan(&lama)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.Error(w, 404, "pembayaran tidak ditemukan")
		return
	} else if err != nil {
		httpx.ServerError(w, err)
		return
	}
	if lama == req.Status {
		httpx.Error(w, 409, "status sudah "+lama)
		return
	}
	if _, err := tx.Exec(`UPDATE pembayaran_bpp SET status_pembayaran = ? WHERE id_bayar = ?`, req.Status, id); err != nil {
		httpx.ServerError(w, err)
		return
	}
	if err := database.InsertLog(tx, "pembayaran_bpp", "UPDATE", c.IDUser,
		map[string]any{"id_bayar": id, "status_pembayaran": lama},
		map[string]any{"id_bayar": id, "status_pembayaran": req.Status}); err != nil {
		httpx.ServerError(w, err)
		return
	}
	if err := tx.Commit(); err != nil {
		httpx.ServerError(w, err)
		return
	}
	httpx.JSON(w, 200, map[string]string{"pesan": "status pembayaran menjadi " + req.Status})
}

// ======================= Slide 10: Kelola Akun =======================

// GET /api/admin/akun?q=&page=
func (a *App) admDaftarAkun(w http.ResponseWriter, r *http.Request) {
	pg := httpx.GetPager(r, 10)
	var wb httpx.Where
	if q := strings.TrimSpace(r.URL.Query().Get("q")); q != "" {
		wb.Add("username LIKE ?", httpx.LikeEscape(q)+"%")
	}
	var total int
	if err := a.db.QueryRow("SELECT COUNT(*) FROM users"+wb.SQL(), wb.Args...).Scan(&total); err != nil {
		httpx.ServerError(w, err)
		return
	}
	rows, err := a.db.Query(`SELECT id_user, username, role, password IS NOT NULL FROM users`+wb.SQL()+
		` ORDER BY id_user DESC LIMIT ? OFFSET ?`, append(wb.Args, pg.Size, pg.Offset())...)
	if err != nil {
		httpx.ServerError(w, err)
		return
	}
	defer rows.Close()
	type item struct {
		IDUser   int64  `json:"id_user"`
		Username string `json:"username"`
		Role     string `json:"role"`
		Password string `json:"password"` // "sudah dibuat" / "belum dibuat" (hash tidak pernah dikirim)
	}
	data := []item{}
	for rows.Next() {
		var it item
		var ada bool
		if err := rows.Scan(&it.IDUser, &it.Username, &it.Role, &ada); err != nil {
			httpx.ServerError(w, err)
			return
		}
		it.Password = "belum dibuat"
		if ada {
			it.Password = "sudah dibuat"
		}
		data = append(data, it)
	}
	if err := rows.Err(); err != nil {
		httpx.ServerError(w, err)
		return
	}
	httpx.JSON(w, 200, httpx.NewPage(data, pg, total))
}

type buatAkunReq struct {
	Username   string `json:"username"`
	Role       string `json:"role"`
	NomorInduk string `json:"nomor_induk"` // NIM (mahasiswa), NID (dosen), atau kode admin
}

// POST /api/admin/akun  -> tombol "Buat akun" (password dikosongkan)
func (a *App) admBuatAkun(w http.ResponseWriter, r *http.Request) {
	c := middleware.ClaimsFrom(r)
	var req buatAkunReq
	if err := httpx.ReadJSON(r, &req); err != nil {
		httpx.Error(w, 400, err.Error())
		return
	}
	req.Username = strings.ToLower(strings.TrimSpace(req.Username))
	if !usernameRe.MatchString(req.Username) {
		httpx.Error(w, 400, "username 3-50 karakter: huruf kecil, angka, titik, garis bawah")
		return
	}
	var cari, kolom string
	switch req.Role {
	case "mahasiswa":
		cari, kolom = "SELECT id_mahasiswa FROM mahasiswa WHERE nim = ?", "id_mahasiswa"
	case "dosen":
		cari, kolom = "SELECT id_dosen FROM dosen WHERE nid = ?", "id_dosen"
	case "admin":
		cari, kolom = "SELECT id_admin FROM admin WHERE kode_admin = ?", "id_admin"
	default:
		httpx.Error(w, 400, "role harus mahasiswa, dosen, atau admin")
		return
	}
	tx, err := a.db.BeginTx(r.Context(), nil)
	if err != nil {
		httpx.ServerError(w, err)
		return
	}
	defer tx.Rollback()
	var idProfil int64
	err = tx.QueryRow(cari, strings.TrimSpace(req.NomorInduk)).Scan(&idProfil)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.Error(w, 404, "data "+req.Role+" dengan nomor induk tersebut tidak ditemukan")
		return
	} else if err != nil {
		httpx.ServerError(w, err)
		return
	}
	// kolom berasal dari daftar tetap di atas, bukan dari input pengguna
	res, err := tx.Exec(`INSERT INTO users (username, password, role, `+kolom+`) VALUES (?, NULL, ?, ?)`,
		req.Username, req.Role, idProfil)
	if err != nil {
		if database.MySQLCode(err) == 1062 {
			httpx.Error(w, 409, "username sudah dipakai atau orang ini sudah punya akun")
			return
		}
		httpx.ServerError(w, err)
		return
	}
	id, _ := res.LastInsertId()
	if err := database.InsertLog(tx, "users", "INSERT", c.IDUser, nil,
		map[string]any{"id_user": id, "username": req.Username, "role": req.Role}); err != nil {
		httpx.ServerError(w, err)
		return
	}
	if err := tx.Commit(); err != nil {
		httpx.ServerError(w, err)
		return
	}
	httpx.JSON(w, 201, map[string]any{"pesan": "akun dibuat, password dikosongkan", "id_user": id})
}

// DELETE /api/admin/akun/{id}  -> tombol "Hapus"
func (a *App) admHapusAkun(w http.ResponseWriter, r *http.Request) {
	c := middleware.ClaimsFrom(r)
	id, ok := httpx.PathID(r, "id")
	if !ok {
		httpx.Error(w, 400, "id tidak valid")
		return
	}
	if id == c.IDUser {
		httpx.Error(w, 400, "tidak bisa menghapus akun sendiri")
		return
	}
	tx, err := a.db.BeginTx(r.Context(), nil)
	if err != nil {
		httpx.ServerError(w, err)
		return
	}
	defer tx.Rollback()
	var username, role string
	err = tx.QueryRow(`SELECT username, role FROM users WHERE id_user = ? FOR UPDATE`, id).Scan(&username, &role)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.Error(w, 404, "akun tidak ditemukan")
		return
	} else if err != nil {
		httpx.ServerError(w, err)
		return
	}
	if _, err := tx.Exec(`DELETE FROM users WHERE id_user = ?`, id); err != nil {
		if code := database.MySQLCode(err); code == 1451 || code == 1217 {
			httpx.Error(w, 409, "akun punya riwayat aktivitas di log audit, jadi tidak bisa dihapus")
			return
		}
		httpx.ServerError(w, err)
		return
	}
	if err := database.InsertLog(tx, "users", "DELETE", c.IDUser,
		map[string]any{"id_user": id, "username": username, "role": role}, nil); err != nil {
		httpx.ServerError(w, err)
		return
	}
	if err := tx.Commit(); err != nil {
		httpx.ServerError(w, err)
		return
	}
	httpx.JSON(w, 200, map[string]string{"pesan": "akun " + username + " dihapus"})
}

// ======================= Slide 11: Laporan BPP admin (ditunda + gagal) =======================

// GET /api/admin/laporan-bpp?periode=&page=
func (a *App) admLaporanBPP(w http.ResponseWriter, r *http.Request) {
	idPeriode, err := a.periodeParam(r)
	if err != nil {
		httpx.ServerError(w, err)
		return
	}
	var wb httpx.Where
	wb.Add("b.status_pembayaran IN ('ditunda', 'gagal')")
	if idPeriode > 0 {
		wb.Add("b.id_periode = ?", idPeriode)
	}
	// Kartu ringkasan per bulan
	rs, err := a.db.Query(`SELECT DATE_FORMAT(b.tanggal_bayar, '%Y-%m') AS bulan, COUNT(*), SUM(b.total_harga)
		FROM pembayaran_bpp b`+wb.SQL()+` GROUP BY bulan ORDER BY bulan`, wb.Args...)
	if err != nil {
		httpx.ServerError(w, err)
		return
	}
	type ringkas struct {
		Bulan  string  `json:"bulan"`
		Jumlah int     `json:"jumlah_pembayaran"`
		Total  float64 `json:"total"`
	}
	perBulan := []ringkas{}
	for rs.Next() {
		var x ringkas
		if err := rs.Scan(&x.Bulan, &x.Jumlah, &x.Total); err != nil {
			rs.Close()
			httpx.ServerError(w, err)
			return
		}
		perBulan = append(perBulan, x)
	}
	rs.Close()

	pg := httpx.GetPager(r, 8)
	total := 0
	for _, x := range perBulan {
		total += x.Jumlah
	}
	rows, err := a.db.Query(`SELECT b.id_bayar, m.nama_lengkap, m.nim, DATE_FORMAT(b.tanggal_bayar, '%Y-%m'),
			b.total_harga, b.status_pembayaran
		FROM pembayaran_bpp b JOIN mahasiswa m ON m.id_mahasiswa = b.id_mahasiswa`+wb.SQL()+
		` ORDER BY b.tanggal_bayar DESC, b.id_bayar DESC LIMIT ? OFFSET ?`, append(wb.Args, pg.Size, pg.Offset())...)
	if err != nil {
		httpx.ServerError(w, err)
		return
	}
	defer rows.Close()
	type item struct {
		IDBayar   int64   `json:"id_bayar"`
		Mahasiswa string  `json:"mahasiswa"`
		NIM       string  `json:"nim"`
		Bulan     string  `json:"bulan"`
		Total     float64 `json:"total"`
		Status    string  `json:"status"`
	}
	data := []item{}
	for rows.Next() {
		var it item
		if err := rows.Scan(&it.IDBayar, &it.Mahasiswa, &it.NIM, &it.Bulan, &it.Total, &it.Status); err != nil {
			httpx.ServerError(w, err)
			return
		}
		data = append(data, it)
	}
	if err := rows.Err(); err != nil {
		httpx.ServerError(w, err)
		return
	}
	httpx.JSON(w, 200, map[string]any{"per_bulan": perBulan, "daftar": httpx.NewPage(data, pg, total)})
}

// ======================= Halaman 10: Edit akun (U pada CRUD users) =======================

type editAkunReq struct {
	Username      string `json:"username"`
	ResetPassword bool   `json:"reset_password"` // true -> password dikosongkan, pengguna membuat ulang
}

// PUT /api/admin/akun/{id}
// Role tidak bisa diubah karena akun terikat ke satu data mahasiswa/dosen/admin.
func (a *App) admEditAkun(w http.ResponseWriter, r *http.Request) {
	c := middleware.ClaimsFrom(r)
	id, ok := httpx.PathID(r, "id")
	if !ok {
		httpx.Error(w, 400, "id tidak valid")
		return
	}
	var req editAkunReq
	if err := httpx.ReadJSON(r, &req); err != nil {
		httpx.Error(w, 400, err.Error())
		return
	}
	req.Username = strings.ToLower(strings.TrimSpace(req.Username))
	if !usernameRe.MatchString(req.Username) {
		httpx.Error(w, 400, "username 3-50 karakter: huruf kecil, angka, titik, garis bawah")
		return
	}
	if req.ResetPassword && id == c.IDUser {
		httpx.Error(w, 400, "tidak bisa mengosongkan password akun sendiri")
		return
	}
	tx, err := a.db.BeginTx(r.Context(), nil)
	if err != nil {
		httpx.ServerError(w, err)
		return
	}
	defer tx.Rollback()
	var lama string
	var adaPassword bool
	err = tx.QueryRow(`SELECT username, password IS NOT NULL FROM users WHERE id_user = ? FOR UPDATE`, id).
		Scan(&lama, &adaPassword)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.Error(w, 404, "akun tidak ditemukan")
		return
	} else if err != nil {
		httpx.ServerError(w, err)
		return
	}
	q := `UPDATE users SET username = ? WHERE id_user = ?`
	if req.ResetPassword {
		q = `UPDATE users SET username = ?, password = NULL WHERE id_user = ?`
	}
	if _, err := tx.Exec(q, req.Username, id); err != nil {
		if database.MySQLCode(err) == 1062 {
			httpx.Error(w, 409, "username sudah dipakai")
			return
		}
		httpx.ServerError(w, err)
		return
	}
	if err := database.InsertLog(tx, "users", "UPDATE", c.IDUser,
		map[string]any{"id_user": id, "username": lama, "password_ada": adaPassword},
		map[string]any{"id_user": id, "username": req.Username, "password_ada": adaPassword && !req.ResetPassword}); err != nil {
		httpx.ServerError(w, err)
		return
	}
	if err := tx.Commit(); err != nil {
		httpx.ServerError(w, err)
		return
	}
	pesan := "akun " + req.Username + " diperbarui"
	if req.ResetPassword {
		pesan += ", password dikosongkan"
	}
	httpx.JSON(w, 200, map[string]string{"pesan": pesan})
}
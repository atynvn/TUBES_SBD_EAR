package handler

import (
	"net/http"

	"backend/internal/middleware"
)

// Routes mendaftarkan semua endpoint. Nomor halaman mengikuti Design UI Tubes SBD.pdf.
func (a *App) Routes() http.Handler {
	mhs := middleware.Auth(a.cfg.JWTSecret, "mahasiswa")
	dsn := middleware.Auth(a.cfg.JWTSecret, "dosen")
	adm := middleware.Auth(a.cfg.JWTSecret, "admin")
	semua := middleware.Auth(a.cfg.JWTSecret)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", a.health)

	// Halaman 1: login
	mux.HandleFunc("POST /api/login", a.login)
	mux.HandleFunc("POST /api/buat-password", a.buatPassword)
	mux.HandleFunc("GET /api/me", semua(a.me))
	mux.HandleFunc("GET /api/prodi", semua(a.daftarProdi))
	mux.HandleFunc("GET /api/periode", semua(a.daftarPeriode))

	// Halaman 2-4: mahasiswa
	mux.HandleFunc("GET /api/mahasiswa/kelas", mhs(a.mhsDaftarKelas))
	mux.HandleFunc("GET /api/mahasiswa/krs", mhs(a.mhsKRSSaya))
	mux.HandleFunc("POST /api/mahasiswa/krs", mhs(a.mhsKirimKRS))
	mux.HandleFunc("GET /api/mahasiswa/tagihan", mhs(a.mhsTagihan))
	mux.HandleFunc("GET /api/mahasiswa/pembayaran", mhs(a.mhsRiwayatBayar))
	mux.HandleFunc("POST /api/mahasiswa/pembayaran", mhs(a.mhsBayar))
	mux.HandleFunc("DELETE /api/mahasiswa/pembayaran/{id}", mhs(a.mhsBatalBayar))
	mux.HandleFunc("GET /api/mahasiswa/laporan-bpp", mhs(a.mhsLaporanBPP))

	// Halaman 5-7: dosen
	mux.HandleFunc("GET /api/dosen/prodi", dsn(a.dsnDaftarProdi))
	mux.HandleFunc("PUT /api/dosen/prodi/{id}", dsn(a.dsnPilihProdi))
	mux.HandleFunc("DELETE /api/dosen/prodi/{id}", dsn(a.dsnLepasProdi))
	mux.HandleFunc("GET /api/dosen/kelas", dsn(a.dsnDaftarKelas))
	mux.HandleFunc("POST /api/dosen/kelas/{id}/ampu", dsn(a.dsnAmpu))
	mux.HandleFunc("POST /api/dosen/kelas/{id}/lepas", dsn(a.dsnLepas))
	mux.HandleFunc("GET /api/dosen/top-ipk", dsn(a.dsnTopIPK))

	// Halaman 8-11: admin
	mux.HandleFunc("GET /api/admin/krs", adm(a.admDaftarKRS))
	mux.HandleFunc("PATCH /api/admin/krs/{id}", adm(a.admPutuskanKRS))
	mux.HandleFunc("GET /api/admin/pembayaran", adm(a.admDaftarBayar))
	mux.HandleFunc("PATCH /api/admin/pembayaran/{id}", adm(a.admUbahBayar))
	mux.HandleFunc("GET /api/admin/akun", adm(a.admDaftarAkun))
	mux.HandleFunc("POST /api/admin/akun", adm(a.admBuatAkun))
	mux.HandleFunc("PUT /api/admin/akun/{id}", adm(a.admEditAkun))
	mux.HandleFunc("DELETE /api/admin/akun/{id}", adm(a.admHapusAkun))
	mux.HandleFunc("GET /api/admin/laporan-bpp", adm(a.admLaporanBPP))

	return middleware.Logger(middleware.CORS(a.cfg.CORSOrigin, mux))
}
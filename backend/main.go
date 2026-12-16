package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
	"unicode"

	_ "github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
)

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Aktivasi akun: user membuat password sendiri satu kali,
// dengan membuktikan bahwa dia pemilik akun (nomor induk + tanggal lahir).
type AktivasiRequest struct {
	Username           string `json:"username"`
	NomorInduk         string `json:"nomor_induk"`   // NIM / NID / kode_admin
	TanggalLahir       string `json:"tanggal_lahir"` // format YYYY-MM-DD
	Password           string `json:"password"`
	KonfirmasiPassword string `json:"konfirmasi_password"`
}

type ResetPasswordRequest struct {
	Username string `json:"username"`
}

// validasiPassword: minimal 8 karakter, mengandung huruf dan angka
func validasiPassword(pw string) string {
	if len(pw) < 8 {
		return "password minimal 8 karakter"
	}
	if len(pw) > 72 {
		return "password maksimal 72 karakter"
	}
	adaHuruf, adaAngka := false, false
	for _, c := range pw {
		switch {
		case unicode.IsLetter(c):
			adaHuruf = true
		case unicode.IsDigit(c):
			adaAngka = true
		}
	}
	if !adaHuruf || !adaAngka {
		return "password harus mengandung huruf dan angka"
	}
	return ""
}

type CreateUserRequest struct {
	Username   string `json:"username"`
	Role       string `json:"role"`        // "admin" | "dosen" | "mahasiswa"
	NomorInduk string `json:"nomor_induk"` // NIM (mahasiswa) / NID (dosen) / kode_admin (admin)
}

func getEnv(key, fallback string) string {
	val := strings.TrimSpace(os.Getenv(key))
	if val == "" {
		return fallback
	}
	return val
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	dbHost := getEnv("DB_HOST", "127.0.0.1")
	dbPort := getEnv("DB_PORT", "3306")
	dbUser := getEnv("DB_USER", "root")
	dbPass := getEnv("DB_PASS", "")
	dbName := getEnv("DB_NAME", "kampus_baru")
	appPort := getEnv("PORT", "8080")
	initJWT()

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&loc=Local", dbUser, dbPass, dbHost, dbPort, dbName)
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("gagal membuka koneksi database: %v", err)
	}
	defer db.Close()

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		log.Fatalf("gagal ping ke MySQL: %v", err)
	}
	log.Printf("Terhubung ke MySQL database '%s' di %s:%s", dbName, dbHost, dbPort)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"status":   "ok",
			"database": dbName,
		})
	})

	// 1. Login berdasarkan username, password (bcrypt), dan role dari tabel users
	mux.HandleFunc("POST /api/auth/login", func(w http.ResponseWriter, r *http.Request) {
		var req LoginRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "format JSON tidak valid"})
			return
		}
		req.Username = strings.TrimSpace(req.Username)
		if req.Username == "" || req.Password == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "username dan password wajib diisi"})
			return
		}

		var (
			idUser   int
			username string
			hashPass sql.NullString // NULL = akun belum diaktivasi
			role     string
			idMhs    sql.NullInt64
			idDosen  sql.NullInt64
			idAdmin  sql.NullInt64
		)

		err := db.QueryRow(`
			SELECT id_user, username, password, role, id_mahasiswa, id_dosen, id_admin
			FROM users
			WHERE username = ?
			LIMIT 1
		`, req.Username).Scan(&idUser, &username, &hashPass, &role, &idMhs, &idDosen, &idAdmin)

		if err == sql.ErrNoRows {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "username atau password salah"})
			return
		}
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "kesalahan server saat login"})
			return
		}

		if !hashPass.Valid {
			writeJSON(w, http.StatusForbidden, map[string]string{
				"error": "akun belum diaktivasi. Silakan aktivasi akun terlebih dahulu.",
				"kode":  "belum_aktivasi",
			})
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(hashPass.String), []byte(req.Password)); err != nil {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "username atau password salah"})
			return
		}

		// ref_id = id entitas sesuai role, disimpan di dalam token
		refID := 0
		switch role {
		case "mahasiswa":
			refID = int(idMhs.Int64)
		case "dosen":
			refID = int(idDosen.Int64)
		case "admin":
			refID = int(idAdmin.Int64)
		}
		token, err := buatToken(idUser, username, role, refID)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal membuat token login"})
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"message":      "login berhasil",
			"token":        token,
			"id_user":      idUser,
			"username":     username,
			"role":         role,
			"id_mahasiswa": nullIntPtr(idMhs),
			"id_dosen":     nullIntPtr(idDosen),
			"id_admin":     nullIntPtr(idAdmin),
		})
	})

	// 2. Aktivasi akun: user membuat password sendiri, HANYA SEKALI (saat password masih NULL)
	mux.HandleFunc("POST /api/auth/aktivasi", func(w http.ResponseWriter, r *http.Request) {
		var req AktivasiRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "format JSON tidak valid"})
			return
		}
		req.Username = strings.TrimSpace(req.Username)
		req.NomorInduk = strings.TrimSpace(req.NomorInduk)
		req.TanggalLahir = strings.TrimSpace(req.TanggalLahir)

		if req.Username == "" || req.NomorInduk == "" || req.TanggalLahir == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "username, nomor induk, dan tanggal lahir wajib diisi"})
			return
		}
		if _, err := time.Parse("2006-01-02", req.TanggalLahir); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "format tanggal lahir tidak valid (YYYY-MM-DD)"})
			return
		}
		if pesan := validasiPassword(req.Password); pesan != "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": pesan})
			return
		}
		if req.Password != req.KonfirmasiPassword {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "konfirmasi password tidak sama"})
			return
		}

		// Ambil akun beserta nomor induk & tanggal lahir pemiliknya (sesuai role)
		var (
			idUser       int
			sudahAktif   bool
			nomorInduk   sql.NullString
			tanggalLahir sql.NullTime
		)
		err := db.QueryRow(`
			SELECT u.id_user,
			       u.password IS NOT NULL AS sudah_aktif,
			       COALESCE(m.nim, d.nid, a.kode_admin) AS nomor_induk,
			       COALESCE(m.tanggal_lahir, d.tanggal_lahir, a.tanggal_lahir) AS tanggal_lahir
			FROM users u
			LEFT JOIN mahasiswa m ON m.id_mahasiswa = u.id_mahasiswa
			LEFT JOIN dosen d     ON d.id_dosen     = u.id_dosen
			LEFT JOIN admin a     ON a.id_admin     = u.id_admin
			WHERE u.username = ?
			LIMIT 1
		`, req.Username).Scan(&idUser, &sudahAktif, &nomorInduk, &tanggalLahir)

		// Pesan dibuat umum agar tidak membocorkan data mana yang salah
		const pesanTidakCocok = "data verifikasi tidak cocok. Periksa kembali username, nomor induk, dan tanggal lahir."
		if err == sql.ErrNoRows {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": pesanTidakCocok})
			return
		}
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "kesalahan server saat aktivasi"})
			return
		}
		if !nomorInduk.Valid || !tanggalLahir.Valid ||
			nomorInduk.String != req.NomorInduk ||
			tanggalLahir.Time.Format("2006-01-02") != req.TanggalLahir {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": pesanTidakCocok})
			return
		}
		if sudahAktif {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "akun sudah aktif. Jika lupa password, hubungi admin untuk reset password."})
			return
		}

		hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal meng-hash password"})
			return
		}

		// "AND password IS NULL" memastikan aktivasi hanya bisa terjadi sekali
		res, err := db.Exec(`UPDATE users SET password = ? WHERE id_user = ? AND password IS NULL`, string(hashed), idUser)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal menyimpan password"})
			return
		}
		if affected, _ := res.RowsAffected(); affected == 0 {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "akun sudah aktif. Jika lupa password, hubungi admin untuk reset password."})
			return
		}

		writeJSON(w, http.StatusOK, map[string]string{
			"message":  "akun berhasil diaktivasi, silakan login",
			"username": req.Username,
		})
	})

	// 2b. Admin me-reset password akun (password kembali NULL, user harus aktivasi ulang)
	mux.HandleFunc("PATCH /api/admin/users/reset-password", func(w http.ResponseWriter, r *http.Request) {
		if !requireRole(w, r, "admin") {
			return
		}
		var req ResetPasswordRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "format JSON tidak valid"})
			return
		}
		req.Username = strings.TrimSpace(req.Username)
		if req.Username == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "username wajib diisi"})
			return
		}

		// Admin tidak boleh me-reset akunnya sendiri lewat fitur ini
		var idTarget int
		err := db.QueryRow(`SELECT id_user FROM users WHERE username = ? LIMIT 1`, req.Username).Scan(&idTarget)
		if err == sql.ErrNoRows {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "username tidak ditemukan"})
			return
		}
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal mencari akun"})
			return
		}
		claims, _ := ambilClaims(r) // sudah dipastikan sah oleh requireRole
		if claims != nil && claims.Sub == idTarget {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "admin tidak boleh me-reset password akunnya sendiri"})
			return
		}

		if _, err := db.Exec(`UPDATE users SET password = NULL WHERE id_user = ?`, idTarget); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal me-reset password"})
			return
		}

		writeJSON(w, http.StatusOK, map[string]string{
			"message": "password akun '" + req.Username + "' berhasil di-reset. Minta pemilik akun melakukan aktivasi ulang.",
		})
	})

	// 3. Admin membuatkan username + role (password masih kosong/NULL sampai user aktivasi)
	mux.HandleFunc("POST /api/admin/users", func(w http.ResponseWriter, r *http.Request) {
		if !requireRole(w, r, "admin") {
			return
		}

		var req CreateUserRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "format JSON tidak valid"})
			return
		}
		req.Username = strings.TrimSpace(req.Username)
		req.Role = strings.TrimSpace(req.Role)
		req.NomorInduk = strings.TrimSpace(req.NomorInduk)

		if req.Username == "" || (req.Role != "admin" && req.Role != "dosen" && req.Role != "mahasiswa") {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "username dan role (admin/dosen/mahasiswa) wajib valid"})
			return
		}
		if req.NomorInduk == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "NIM / NID / kode admin wajib diisi"})
			return
		}

		// Cari ID entitas berdasarkan nomor induk, supaya admin tidak perlu tahu ID database
		var lookupSQL, labelInduk string
		switch req.Role {
		case "mahasiswa":
			lookupSQL, labelInduk = `SELECT id_mahasiswa FROM mahasiswa WHERE nim = ? LIMIT 1`, "NIM"
		case "dosen":
			lookupSQL, labelInduk = `SELECT id_dosen FROM dosen WHERE nid = ? LIMIT 1`, "NID"
		case "admin":
			lookupSQL, labelInduk = `SELECT id_admin FROM admin WHERE kode_admin = ? LIMIT 1`, "kode admin"
		}
		var refID int
		err := db.QueryRow(lookupSQL, req.NomorInduk).Scan(&refID)
		if err == sql.ErrNoRows {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": labelInduk + " tidak ditemukan untuk role " + req.Role})
			return
		}
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal mencari data pemilik akun"})
			return
		}

		var idMhs, idDosen, idAdmin *int
		switch req.Role {
		case "mahasiswa":
			idMhs = &refID
		case "dosen":
			idDosen = &refID
		case "admin":
			idAdmin = &refID
		}

		// Password dibiarkan NULL: pemilik akun akan membuatnya sendiri lewat Aktivasi Akun
		_, err = db.Exec(`
			INSERT INTO users (username, password, role, id_mahasiswa, id_dosen, id_admin)
			VALUES (?, NULL, ?, ?, ?, ?)
		`, req.Username, req.Role, idMhs, idDosen, idAdmin)
		if err != nil {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "gagal menyimpan akun: username sudah dipakai atau pemilik " + labelInduk + " ini sudah punya akun"})
			return
		}

		writeJSON(w, http.StatusCreated, map[string]any{
			"message":  "akun '" + req.Username + "' berhasil dibuat; berikan username ini kepada pemiliknya untuk aktivasi akun",
			"username": req.Username,
			"role":     req.Role,
		})
	})

	registerDosenCRUDRoutes(mux, db)
	registerMahasiswaCRUDRoutes(mux, db)
	registerTransaksiKRSRoutes(mux, db)
	registerAdminCRUDRoutes(mux, db)
	registerLaporanAgregasiRoutes(mux, db)
	addr := ":" + appPort
	log.Printf("Server backend Go berjalan di http://localhost%s", addr)
	if err := http.ListenAndServe(addr, withCORS(mux)); err != nil {
		log.Fatalf("server berhenti: %v", err)
	}
}

func nullIntPtr(n sql.NullInt64) *int64 {
	if !n.Valid {
		return nil
	}
	v := n.Int64
	return &v
}
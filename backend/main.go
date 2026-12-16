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

	_ "github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
)

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type SetPasswordRequest struct {
	Username    string `json:"username"`
	NewPassword string `json:"new_password"`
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
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-User-Role, X-Mahasiswa-ID, X-Dosen-ID, X-User-ID")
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
			hashPass string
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

		if err := bcrypt.CompareHashAndPassword([]byte(hashPass), []byte(req.Password)); err != nil {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "username atau password salah"})
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"message":      "login berhasil",
			"id_user":      idUser,
			"username":     username,
			"role":         role,
			"id_mahasiswa": nullIntPtr(idMhs),
			"id_dosen":     nullIntPtr(idDosen),
			"id_admin":     nullIntPtr(idAdmin),
		})
	})

	// 2. Pengguna membuat / mengatur ulang password sendiri (di-hash bcrypt)
	mux.HandleFunc("POST /api/auth/set-password", func(w http.ResponseWriter, r *http.Request) {
		var req SetPasswordRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "format JSON tidak valid"})
			return
		}
		req.Username = strings.TrimSpace(req.Username)
		if req.Username == "" || len(req.NewPassword) < 6 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "username wajib diisi dan password minimal 6 karakter"})
			return
		}

		hashed, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal meng-hash password"})
			return
		}

		res, err := db.Exec(`UPDATE users SET password = ? WHERE username = ?`, string(hashed), req.Username)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal memperbarui password"})
			return
		}

		affected, _ := res.RowsAffected()
		if affected == 0 {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "username tidak ditemukan"})
			return
		}

		writeJSON(w, http.StatusOK, map[string]string{
			"message":  "password berhasil disimpan",
			"username": req.Username,
		})
	})

	// 3. Admin membuatkan username + role + relasi id (password awal terkunci hingga user set-password)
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

		// Placeholder terkunci (bukan password aktif) sampai user menjalankan set-password
		lockedHash, err := bcrypt.GenerateFromPassword([]byte("!LOCKED_INITIAL_ACCOUNT!"), bcrypt.DefaultCost)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal membuat akun awal"})
			return
		}

		_, err = db.Exec(`
			INSERT INTO users (username, password, role, id_mahasiswa, id_dosen, id_admin)
			VALUES (?, ?, ?, ?, ?, ?)
		`, req.Username, string(lockedHash), req.Role, idMhs, idDosen, idAdmin)
		if err != nil {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "gagal menyimpan akun: username sudah dipakai atau pemilik " + labelInduk + " ini sudah punya akun"})
			return
		}

		writeJSON(w, http.StatusCreated, map[string]any{
			"message":  "akun '" + req.Username + "' berhasil dibuat; berikan username ini kepada pemiliknya untuk membuat password sendiri",
			"username": req.Username,
			"role":     req.Role,
		})
	})

	registerDosenCRUDRoutes(mux, db)
	registerMahasiswaCRUDRoutes(mux, db)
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
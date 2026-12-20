package handler

import (
	"database/sql"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"

	"backend/internal/httpx"
	"backend/internal/middleware"

	"golang.org/x/crypto/bcrypt"
)

// ---------- Slide 1: Login ----------

type loginReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (a *App) login(w http.ResponseWriter, r *http.Request) {
	var req loginReq
	if err := httpx.ReadJSON(r, &req); err != nil {
		httpx.Error(w, 400, err.Error())
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	if req.Username == "" || req.Password == "" {
		httpx.Error(w, 400, "username dan password wajib diisi")
		return
	}
	var (
		id                  int64
		hash                sql.NullString
		role                string
		idMhs, idDsn, idAdm sql.NullInt64
	)
	err := a.db.QueryRow(`SELECT id_user, password, role, id_mahasiswa, id_dosen, id_admin
		FROM users WHERE username = ?`, req.Username).Scan(&id, &hash, &role, &idMhs, &idDsn, &idAdm)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.Error(w, 401, "username atau password salah")
		return
	} else if err != nil {
		httpx.ServerError(w, err)
		return
	}
	if !hash.Valid {
		// Akun dibuat admin, password belum dibuat pengguna
		httpx.JSON(w, 403, map[string]any{"error": "password belum dibuat", "perlu_buat_password": true})
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(hash.String), []byte(req.Password)) != nil {
		httpx.Error(w, 401, "username atau password salah")
		return
	}

	var idProfil int64
	var q string
	switch role {
	case "mahasiswa":
		idProfil, q = idMhs.Int64, "SELECT nama_lengkap FROM mahasiswa WHERE id_mahasiswa = ?"
	case "dosen":
		idProfil, q = idDsn.Int64, "SELECT nama_lengkap FROM dosen WHERE id_dosen = ?"
	default:
		idProfil, q = idAdm.Int64, "SELECT nama_lengkap FROM admin WHERE id_admin = ?"
	}
	var nama string
	if err := a.db.QueryRow(q, idProfil).Scan(&nama); err != nil {
		httpx.ServerError(w, err)
		return
	}

	exp := time.Now().Add(8 * time.Hour)
	claims := middleware.Claims{IDUser: id, Role: role, IDProfil: idProfil, Nama: nama}
	token, err := middleware.NewToken(a.cfg.JWTSecret, claims, exp)
	if err != nil {
		httpx.ServerError(w, err)
		return
	}
	httpx.JSON(w, 200, map[string]any{"token": token, "role": role, "nama": nama, "kedaluwarsa": exp})
}

// ---------- Pengguna baru membuat password sendiri (password masih NULL) ----------

type buatPasswordReq struct {
	Username   string `json:"username"`
	Password   string `json:"password"`
	Konfirmasi string `json:"konfirmasi"`
}

func (a *App) buatPassword(w http.ResponseWriter, r *http.Request) {
	var req buatPasswordReq
	if err := httpx.ReadJSON(r, &req); err != nil {
		httpx.Error(w, 400, err.Error())
		return
	}
	if len(req.Password) < 8 {
		httpx.Error(w, 400, "password minimal 8 karakter")
		return
	}
	if req.Password != req.Konfirmasi {
		httpx.Error(w, 400, "konfirmasi password tidak sama")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		httpx.ServerError(w, err)
		return
	}
	res, err := a.db.Exec(`UPDATE users SET password = ? WHERE username = ? AND password IS NULL`,
		string(hash), strings.TrimSpace(req.Username))
	if err != nil {
		httpx.ServerError(w, err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		httpx.Error(w, 409, "akun tidak ditemukan atau password sudah pernah dibuat")
		return
	}
	httpx.JSON(w, 200, map[string]string{"pesan": "password berhasil dibuat, silakan masuk"})
}

func (a *App) me(w http.ResponseWriter, r *http.Request) {
	c := middleware.ClaimsFrom(r)
	httpx.JSON(w, 200, map[string]any{"id_user": c.IDUser, "role": c.Role, "nama": c.Nama})
}

var usernameRe = regexp.MustCompile(`^[a-z0-9._]{3,50}$`)

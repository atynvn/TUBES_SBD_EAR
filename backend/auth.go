package main

// auth.go – Login berbasis token (format JWT, algoritma HS256).
//
// Alur:
//  1. User login -> backend membuat token bertanda tangan (HMAC-SHA256)
//     berisi id_user, username, role, dan ref_id (id_mahasiswa / id_dosen / id_admin).
//  2. Frontend menyimpan token dan mengirimnya di setiap request:
//     Authorization: Bearer <token>
//  3. Backend memverifikasi tanda tangan & masa berlaku token.
//     Role dan identitas user DIAMBIL DARI TOKEN, bukan dari header yang
//     bisa diketik sembarangan oleh orang lain.
//
// Kunci rahasia dibaca dari environment variable JWT_SECRET (tidak ditulis di kode).

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"
)

const masaBerlakuToken = 8 * time.Hour

var jwtSecret []byte

// TokenClaims adalah isi token.
type TokenClaims struct {
	Sub      int    `json:"sub"`      // id_user
	Username string `json:"username"` // username
	Role     string `json:"role"`     // admin | dosen | mahasiswa
	RefID    int    `json:"ref_id"`   // id_mahasiswa / id_dosen / id_admin sesuai role
	Exp      int64  `json:"exp"`      // waktu kedaluwarsa (unix detik)
}

// initJWT menyiapkan kunci rahasia dari env JWT_SECRET.
// Jika kosong, dibuat kunci acak (token jadi tidak berlaku setelah server di-restart).
func initJWT() {
	secret := getEnv("JWT_SECRET", "")
	if secret == "" {
		buf := make([]byte, 32)
		if _, err := rand.Read(buf); err != nil {
			log.Fatalf("gagal membuat kunci JWT acak: %v", err)
		}
		jwtSecret = buf
		log.Println("PERINGATAN: JWT_SECRET belum diatur, memakai kunci acak sementara. " +
			"Semua user harus login ulang setiap kali server di-restart.")
		return
	}
	if len(secret) < 32 {
		log.Println("PERINGATAN: JWT_SECRET sebaiknya minimal 32 karakter.")
	}
	jwtSecret = []byte(secret)
}

var b64 = base64.RawURLEncoding

func tandaTangan(data string) string {
	mac := hmac.New(sha256.New, jwtSecret)
	mac.Write([]byte(data))
	return b64.EncodeToString(mac.Sum(nil))
}

// buatToken membuat token JWT HS256 untuk user yang berhasil login.
func buatToken(idUser int, username, role string, refID int) (string, error) {
	header := b64.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	payloadJSON, err := json.Marshal(TokenClaims{
		Sub:      idUser,
		Username: username,
		Role:     role,
		RefID:    refID,
		Exp:      time.Now().Add(masaBerlakuToken).Unix(),
	})
	if err != nil {
		return "", err
	}
	payload := b64.EncodeToString(payloadJSON)
	return header + "." + payload + "." + tandaTangan(header+"."+payload), nil
}

var errTokenTidakValid = errors.New("token tidak valid")

// bacaToken memverifikasi token dan mengembalikan isinya.
func bacaToken(token string) (*TokenClaims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, errTokenTidakValid
	}
	ttdBenar := tandaTangan(parts[0] + "." + parts[1])
	if !hmac.Equal([]byte(ttdBenar), []byte(parts[2])) {
		return nil, errTokenTidakValid
	}
	payloadJSON, err := b64.DecodeString(parts[1])
	if err != nil {
		return nil, errTokenTidakValid
	}
	var claims TokenClaims
	if err := json.Unmarshal(payloadJSON, &claims); err != nil {
		return nil, errTokenTidakValid
	}
	if time.Now().Unix() > claims.Exp {
		return nil, errors.New("token sudah kedaluwarsa, silakan login ulang")
	}
	return &claims, nil
}

// ambilClaims membaca token dari header "Authorization: Bearer <token>".
func ambilClaims(r *http.Request) (*TokenClaims, error) {
	auth := strings.TrimSpace(r.Header.Get("Authorization"))
	if !strings.HasPrefix(auth, "Bearer ") {
		return nil, errors.New("token tidak ditemukan, silakan login")
	}
	return bacaToken(strings.TrimSpace(strings.TrimPrefix(auth, "Bearer ")))
}

// requireRole memastikan request membawa token sah dengan role yang diizinkan.
// 401 = belum login / token tidak sah, 403 = sudah login tapi role tidak sesuai.
func requireRole(w http.ResponseWriter, r *http.Request, allowedRoles ...string) bool {
	claims, err := ambilClaims(r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": err.Error()})
		return false
	}
	for _, allowed := range allowedRoles {
		if claims.Role == allowed {
			return true
		}
	}
	writeJSON(w, http.StatusForbidden, map[string]string{
		"error": "akses ditolak: fitur ini khusus untuk role yang diizinkan",
	})
	return false
}

// refIDDariToken mengambil id_mahasiswa / id_dosen / id_admin dari token.
func refIDDariToken(r *http.Request) (int, error) {
	claims, err := ambilClaims(r)
	if err != nil {
		return 0, err
	}
	if claims.RefID <= 0 {
		return 0, errTokenTidakValid
	}
	return claims.RefID, nil
}
// Package middleware: pemeriksaan token JWT + role, CORS, dan log request.
package middleware

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"backend/internal/httpx"
)

// Claims adalah isi token JWT.
type Claims struct {
	IDUser   int64  `json:"id_user"`
	Role     string `json:"role"`
	IDProfil int64  `json:"id_profil"` // id_mahasiswa / id_dosen / id_admin sesuai role
	Nama     string `json:"nama"`
	jwt.RegisteredClaims
}

type ctxKey struct{}

// ClaimsFrom mengambil data login dari request yang sudah lolos Auth.
func ClaimsFrom(r *http.Request) *Claims { return r.Context().Value(ctxKey{}).(*Claims) }

// NewToken membuat token HS256 yang berlaku sampai exp.
func NewToken(secret []byte, c Claims, exp time.Time) (string, error) {
	c.RegisteredClaims = jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(exp)}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(secret)
}

// Auth memeriksa header "Authorization: Bearer <token>".
// Jika roles diisi, hanya role tersebut yang boleh lewat (RBAC di level aplikasi).
func Auth(secret []byte, roles ...string) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			h := r.Header.Get("Authorization")
			if !strings.HasPrefix(h, "Bearer ") {
				httpx.Error(w, 401, "token tidak ada")
				return
			}
			c := &Claims{}
			_, err := jwt.ParseWithClaims(strings.TrimPrefix(h, "Bearer "), c,
				func(t *jwt.Token) (any, error) { return secret, nil },
				jwt.WithValidMethods([]string{"HS256"}))
			if err != nil {
				httpx.Error(w, 401, "token tidak valid atau kedaluwarsa")
				return
			}
			if len(roles) > 0 {
				ok := false
				for _, role := range roles {
					ok = ok || c.Role == role
				}
				if !ok {
					httpx.Error(w, 403, "akses ditolak untuk role "+c.Role)
					return
				}
			}
			next(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, c)))
		}
	}
}

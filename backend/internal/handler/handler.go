// Package handler berisi semua endpoint API, dikelompokkan per role:
// auth.go (login), mahasiswa.go, dosen.go, admin.go, umum.go.
package handler

import (
	"database/sql"
	"net/http"

	"backend/internal/config"
	"backend/internal/httpx"
)

// App menyimpan dependensi yang dipakai semua handler.
type App struct {
	db  *sql.DB
	cfg config.Config
	bpp map[int]float64 // tarif BPP per prodi (dibaca dari data pembayaran saat start)
}

// New membuat App dan membaca tarif BPP dari database.
func New(db *sql.DB, cfg config.Config) (*App, error) {
	a := &App{db: db, cfg: cfg}
	if err := a.loadTarifBPP(); err != nil {
		return nil, err
	}
	return a, nil
}

func (a *App) health(w http.ResponseWriter, r *http.Request) {
	if err := a.db.PingContext(r.Context()); err != nil {
		httpx.Error(w, 503, "database tidak terhubung")
		return
	}
	httpx.JSON(w, 200, map[string]string{"status": "ok"})
}

// loadTarifBPP: ERD belum punya tabel tarif, jadi tarif BPP tiap prodi diambil dari
// nominal pembayaran yang paling sering muncul di prodi itu (dibaca sekali saat start).
func (a *App) loadTarifBPP() error {
	rows, err := a.db.Query(`SELECT x.id_prodi, x.total_harga FROM (
			SELECT m.id_prodi, b.total_harga, COUNT(*) AS n,
			       ROW_NUMBER() OVER (PARTITION BY m.id_prodi ORDER BY COUNT(*) DESC, b.total_harga DESC) AS rn
			FROM pembayaran_bpp b JOIN mahasiswa m ON m.id_mahasiswa = b.id_mahasiswa
			GROUP BY m.id_prodi, b.total_harga) x
		WHERE x.rn = 1`)
	if err != nil {
		return err
	}
	defer rows.Close()
	a.bpp = map[int]float64{}
	for rows.Next() {
		var prodi int
		var tarif float64
		if err := rows.Scan(&prodi, &tarif); err != nil {
			return err
		}
		a.bpp[prodi] = tarif
	}
	return rows.Err()
}

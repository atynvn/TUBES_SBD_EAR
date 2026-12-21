package handler

import (
	"net/http"

	"backend/internal/database"
	"backend/internal/httpx"
)

// Data umum untuk semua role (dropdown prodi & periode).

// GET /api/periode  -> pilihan periode (dropdown)
func (a *App) daftarPeriode(w http.ResponseWriter, r *http.Request) {
	rows, err := a.db.Query(`SELECT id_periode, tahun_akademik, semester, status_periode
		FROM periode_akademik ORDER BY id_periode DESC`)
	if err != nil {
		httpx.ServerError(w, err)
		return
	}
	defer rows.Close()
	type item struct {
		database.Periode
		Status string `json:"status_periode"`
	}
	data := []item{}
	for rows.Next() {
		var it item
		if err := rows.Scan(&it.ID, &it.TahunAkademik, &it.Semester, &it.Status); err != nil {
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

// GET /api/prodi  -> pilihan prodi (dropdown di semua halaman)
func (a *App) daftarProdi(w http.ResponseWriter, r *http.Request) {
	rows, err := a.db.Query(`SELECT pr.id_prodi, pr.nama_prodi, f.nama_fakultas FROM prodi pr
		JOIN fakultas f ON f.id_fakultas = pr.id_fakultas ORDER BY pr.id_prodi`)
	if err != nil {
		httpx.ServerError(w, err)
		return
	}
	defer rows.Close()
	type item struct {
		ID       int    `json:"id_prodi"`
		Nama     string `json:"nama_prodi"`
		Fakultas string `json:"fakultas"`
	}
	data := []item{}
	for rows.Next() {
		var it item
		if err := rows.Scan(&it.ID, &it.Nama, &it.Fakultas); err != nil {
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
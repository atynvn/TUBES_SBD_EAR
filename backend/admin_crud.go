package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

type UpdateKRSStatusRequest struct {
	StatusPersetujuan string `json:"status_persetujuan"` // "menunggu" | "disetujui" | "ditolak"
}

type UpdateBPPStatusRequest struct {
	StatusPembayaran string `json:"status_pembayaran"` // "ditunda" | "lunas" | "gagal"
}

func registerAdminCRUDRoutes(mux *http.ServeMux, db *sql.DB) {
	// 1. Lihat & cari data krs_mahasiswa lintas mahasiswa dengan paginasi (anti load 1 juta baris)
	mux.HandleFunc("GET /api/admin/krs", func(w http.ResponseWriter, r *http.Request) {
		if !requireRole(w, r, "admin") {
			return
		}

		page, limit, offset := parsePagination(r)
		status := strings.TrimSpace(r.URL.Query().Get("status"))
		semesterStr := strings.TrimSpace(r.URL.Query().Get("semester"))
		idMhsStr := strings.TrimSpace(r.URL.Query().Get("id_mahasiswa"))
		q := strings.TrimSpace(r.URL.Query().Get("q"))

		where := []string{"1=1"}
		var args []any

		if status != "" {
			if status != "menunggu" && status != "disetujui" && status != "ditolak" {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "parameter status tidak valid (menunggu/disetujui/ditolak)"})
				return
			}
			where = append(where, "k.status_persetujuan = ?")
			args = append(args, status)
		}
		if semesterStr != "" {
			sem, err := strconv.Atoi(semesterStr)
			if err != nil || sem <= 0 {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "parameter semester tidak valid"})
				return
			}
			where = append(where, "k.semester = ?")
			args = append(args, sem)
		}
		if idMhsStr != "" {
			idMhs, err := strconv.Atoi(idMhsStr)
			if err != nil || idMhs <= 0 {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "parameter id_mahasiswa tidak valid"})
				return
			}
			where = append(where, "k.id_mahasiswa = ?")
			args = append(args, idMhs)
		}
		if q != "" {
			where = append(where, "(m.nim LIKE ? OR m.nama LIKE ? OR mk.kode_mk LIKE ? OR mk.nama_mk LIKE ?)")
			like := "%" + q + "%"
			args = append(args, like, like, like, like)
		}

		whereClause := strings.Join(where, " AND ")

		var total int
		countSQL := `
			SELECT COUNT(*)
			FROM krs_mahasiswa k
			JOIN mahasiswa m ON m.id_mahasiswa = k.id_mahasiswa
			JOIN matakuliah mk ON mk.id_matakuliah = k.id_matakuliah
			WHERE ` + whereClause
		if err := db.QueryRow(countSQL, args...).Scan(&total); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal menghitung total data KRS"})
			return
		}

		dataSQL := `
			SELECT k.id_krs, k.id_mahasiswa, m.nim, m.nama AS nama_mahasiswa,
			       k.id_matakuliah, mk.kode_mk, mk.nama_mk, mk.sks,
			       k.semester, k.status_persetujuan, k.tanggal_submit
			FROM krs_mahasiswa k
			JOIN mahasiswa m ON m.id_mahasiswa = k.id_mahasiswa
			JOIN matakuliah mk ON mk.id_matakuliah = k.id_matakuliah
			WHERE ` + whereClause + `
			ORDER BY k.id_krs DESC
			LIMIT ? OFFSET ?
		`
		dataArgs := append(append([]any{}, args...), limit, offset)

		rows, err := db.Query(dataSQL, dataArgs...)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal mengambil data KRS lintas mahasiswa"})
			return
		}
		defer rows.Close()

		var items []map[string]any
		for rows.Next() {
			var idKRS, idMhs, idMK, sks, sem int
			var nim, namaMhs, kodeMK, namaMK, statusPersetujuan, tglSubmit string
			if err := rows.Scan(&idKRS, &idMhs, &nim, &namaMhs, &idMK, &kodeMK, &namaMK, &sks, &sem, &statusPersetujuan, &tglSubmit); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal membaca baris KRS"})
				return
			}
			items = append(items, map[string]any{
				"id_krs":             idKRS,
				"id_mahasiswa":       idMhs,
				"nim":                nim,
				"nama_mahasiswa":     namaMhs,
				"id_matakuliah":      idMK,
				"kode_mk":            kodeMK,
				"nama_mk":            namaMK,
				"sks":                sks,
				"semester":           sem,
				"status_persetujuan": statusPersetujuan,
				"tanggal_submit":     tglSubmit,
			})
		}
		if err := rows.Err(); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "kesalahan iterasi data KRS"})
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"page":  page,
			"limit": limit,
			"total": total,
			"data":  items,
		})
	})

	// 2. Admin mengubah status_persetujuan pada krs_mahasiswa
	mux.HandleFunc("PATCH /api/admin/krs/{id_krs}/status", func(w http.ResponseWriter, r *http.Request) {
		if !requireRole(w, r, "admin") {
			return
		}

		idKRS, err := strconv.Atoi(r.PathValue("id_krs"))
		if err != nil || idKRS <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id_krs tidak valid"})
			return
		}

		var req UpdateKRSStatusRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "format JSON tidak valid"})
			return
		}
		req.StatusPersetujuan = strings.ToLower(strings.TrimSpace(req.StatusPersetujuan))
		if req.StatusPersetujuan != "menunggu" && req.StatusPersetujuan != "disetujui" && req.StatusPersetujuan != "ditolak" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "status_persetujuan harus 'menunggu', 'disetujui', atau 'ditolak'"})
			return
		}

		res, err := db.Exec(`
			UPDATE krs_mahasiswa
			SET status_persetujuan = ?
			WHERE id_krs = ?
		`, req.StatusPersetujuan, idKRS)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal memperbarui status persetujuan KRS"})
			return
		}

		affected, _ := res.RowsAffected()
		if affected == 0 {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "data KRS tidak ditemukan"})
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"message":            "status persetujuan KRS berhasil diperbarui",
			"id_krs":             idKRS,
			"status_persetujuan": req.StatusPersetujuan,
		})
	})

	// 3. Admin menghapus baris KRS tertentu bila diperlukan
	mux.HandleFunc("DELETE /api/admin/krs/{id_krs}", func(w http.ResponseWriter, r *http.Request) {
		if !requireRole(w, r, "admin") {
			return
		}

		idKRS, err := strconv.Atoi(r.PathValue("id_krs"))
		if err != nil || idKRS <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id_krs tidak valid"})
			return
		}

		res, err := db.Exec(`DELETE FROM krs_mahasiswa WHERE id_krs = ?`, idKRS)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal menghapus data KRS"})
			return
		}

		affected, _ := res.RowsAffected()
		if affected == 0 {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "data KRS tidak ditemukan"})
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"message": "data KRS berhasil dihapus oleh admin",
			"id_krs":  idKRS,
		})
	})

	// 4. Lihat & cari data pembayaran_bpp dengan paginasi
	mux.HandleFunc("GET /api/admin/bpp", func(w http.ResponseWriter, r *http.Request) {
		if !requireRole(w, r, "admin") {
			return
		}

		page, limit, offset := parsePagination(r)
		status := strings.TrimSpace(r.URL.Query().Get("status"))
		semesterStr := strings.TrimSpace(r.URL.Query().Get("tingkat_semester"))
		idMhsStr := strings.TrimSpace(r.URL.Query().Get("id_mahasiswa"))
		q := strings.TrimSpace(r.URL.Query().Get("q"))

		where := []string{"1=1"}
		var args []any

		if status != "" {
			if status != "ditunda" && status != "lunas" && status != "gagal" {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "parameter status tidak valid (ditunda/lunas/gagal)"})
				return
			}
			where = append(where, "b.status_pembayaran = ?")
			args = append(args, status)
		}
		if semesterStr != "" {
			sem, err := strconv.Atoi(semesterStr)
			if err != nil || sem <= 0 {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "parameter tingkat_semester tidak valid"})
				return
			}
			where = append(where, "b.tingkat_semester = ?")
			args = append(args, sem)
		}
		if idMhsStr != "" {
			idMhs, err := strconv.Atoi(idMhsStr)
			if err != nil || idMhs <= 0 {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "parameter id_mahasiswa tidak valid"})
				return
			}
			where = append(where, "b.id_mahasiswa = ?")
			args = append(args, idMhs)
		}
		if q != "" {
			where = append(where, "(m.nim LIKE ? OR m.nama LIKE ?)")
			like := "%" + q + "%"
			args = append(args, like, like)
		}

		whereClause := strings.Join(where, " AND ")

		var total int
		countSQL := `
			SELECT COUNT(*)
			FROM pembayaran_bpp b
			JOIN mahasiswa m ON m.id_mahasiswa = b.id_mahasiswa
			WHERE ` + whereClause
		if err := db.QueryRow(countSQL, args...).Scan(&total); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal menghitung total data pembayaran BPP"})
			return
		}

		dataSQL := `
			SELECT b.id_pembayaran, b.id_mahasiswa, m.nim, m.nama AS nama_mahasiswa,
			       b.tingkat_semester, b.jumlah_bayar, b.metode_bayar, b.status_pembayaran, b.tanggal_bayar
			FROM pembayaran_bpp b
			JOIN mahasiswa m ON m.id_mahasiswa = b.id_mahasiswa
			WHERE ` + whereClause + `
			ORDER BY b.id_pembayaran DESC
			LIMIT ? OFFSET ?
		`
		dataArgs := append(append([]any{}, args...), limit, offset)

		rows, err := db.Query(dataSQL, dataArgs...)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal mengambil data pembayaran BPP"})
			return
		}
		defer rows.Close()

		var items []map[string]any
		for rows.Next() {
			var idBayar, idMhs, sem int
			var jumlah float64
			var nim, namaMhs, metode, statusBayar, tglBayar string
			if err := rows.Scan(&idBayar, &idMhs, &nim, &namaMhs, &sem, &jumlah, &metode, &statusBayar, &tglBayar); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal membaca data pembayaran BPP"})
				return
			}
			items = append(items, map[string]any{
				"id_pembayaran":     idBayar,
				"id_mahasiswa":      idMhs,
				"nim":               nim,
				"nama_mahasiswa":    namaMhs,
				"tingkat_semester":  sem,
				"jumlah_bayar":      jumlah,
				"metode_bayar":      metode,
				"status_pembayaran": statusBayar,
				"tanggal_bayar":     tglBayar,
			})
		}
		if err := rows.Err(); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "kesalahan iterasi pembayaran BPP"})
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"page":  page,
			"limit": limit,
			"total": total,
			"data":  items,
		})
	})

	// 5. Admin mengubah status_pembayaran pada pembayaran_bpp
	mux.HandleFunc("PATCH /api/admin/bpp/{id_bayar}/status", func(w http.ResponseWriter, r *http.Request) {
		if !requireRole(w, r, "admin") {
			return
		}

		idBayar, err := strconv.Atoi(r.PathValue("id_bayar"))
		if err != nil || idBayar <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id_pembayaran tidak valid"})
			return
		}

		var req UpdateBPPStatusRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "format JSON tidak valid"})
			return
		}
		req.StatusPembayaran = strings.ToLower(strings.TrimSpace(req.StatusPembayaran))
		if req.StatusPembayaran != "ditunda" && req.StatusPembayaran != "lunas" && req.StatusPembayaran != "gagal" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "status_pembayaran harus 'ditunda', 'lunas', atau 'gagal'"})
			return
		}

		res, err := db.Exec(`
			UPDATE pembayaran_bpp
			SET status_pembayaran = ?
			WHERE id_pembayaran = ?
		`, req.StatusPembayaran, idBayar)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal memperbarui status pembayaran BPP"})
			return
		}

		affected, _ := res.RowsAffected()
		if affected == 0 {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "data pembayaran BPP tidak ditemukan"})
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"message":           "status pembayaran BPP berhasil diperbarui",
			"id_pembayaran":     idBayar,
			"status_pembayaran": req.StatusPembayaran,
		})
	})
}
package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type MahasiswaKRSRequest struct {
	IDMahasiswa     int `json:"id_mahasiswa"`
	IDMatakuliah    int `json:"id_matakuliah"`
	TingkatSemester int `json:"tingkat_semester"`
}

type MahasiswaBPPRequest struct {
	IDMahasiswa     int     `json:"id_mahasiswa"`
	TingkatSemester int     `json:"tingkat_semester"`
	TotalHarga      float64 `json:"total_harga"`
}

func parsePagination(r *http.Request) (page int, limit int, offset int) {
	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil || page < 1 {
		page = 1
	}

	limit, err = strconv.Atoi(r.URL.Query().Get("limit"))
	if err != nil || limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	offset = (page - 1) * limit
	return page, limit, offset
}

func ensureSameMahasiswa(w http.ResponseWriter, r *http.Request, targetID int) bool {
	actorStr := strings.TrimSpace(r.Header.Get("X-Mahasiswa-ID"))
	actorID, err := strconv.Atoi(actorStr)
	if err != nil || actorID <= 0 {
		writeJSON(w, http.StatusForbidden, map[string]string{
			"error": "akses ditolak: identitas mahasiswa (X-Mahasiswa-ID) wajib disertakan",
		})
		return false
	}
	if actorID != targetID {
		writeJSON(w, http.StatusForbidden, map[string]string{
			"error": "akses ditolak: mahasiswa hanya boleh mengakses data miliknya sendiri",
		})
		return false
	}
	return true
}

func registerMahasiswaCRUDRoutes(mux *http.ServeMux, db *sql.DB) {
	// 1. Daftar mata kuliah yang tersedia untuk dipilih mahasiswa
	mux.HandleFunc("GET /api/mahasiswa/matakuliah", func(w http.ResponseWriter, r *http.Request) {
		if !requireRole(w, r, "mahasiswa") {
			return
		}

		q := strings.TrimSpace(r.URL.Query().Get("q"))
		page, limit, offset := parsePagination(r)

		where := []string{"1=1"}
		var args []any

		if q != "" {
			where = append(where, "nama_matakuliah LIKE ?")
			like := "%" + q + "%"
			args = append(args, like)
		}
		whereClause := strings.Join(where, " AND ")

		var total int
		countQuery := "SELECT COUNT(*) FROM matakuliah WHERE " + whereClause
		if err := db.QueryRow(countQuery, args...).Scan(&total); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal menghitung total mata kuliah"})
			return
		}

		dataQuery := `
			SELECT id_matakuliah, nama_matakuliah, jumlah_sks
			FROM matakuliah
			WHERE ` + whereClause + `
			ORDER BY nama_matakuliah ASC
			LIMIT ? OFFSET ?
		`
		dataArgs := append(append([]any{}, args...), limit, offset)

		rows, err := db.Query(dataQuery, dataArgs...)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal mengambil daftar mata kuliah"})
			return
		}
		defer rows.Close()

		var items []map[string]any
		for rows.Next() {
			var idMK, sks int
			var namaMK string
			if err := rows.Scan(&idMK, &namaMK, &sks); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal membaca data mata kuliah"})
				return
			}
			items = append(items, map[string]any{
				"id_matakuliah":   idMK,
				"nama_matakuliah": namaMK,
				"jumlah_sks":      sks,
			})
		}
		if err := rows.Err(); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "kesalahan iterasi data mata kuliah"})
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"page":  page,
			"limit": limit,
			"total": total,
			"data":  items,
		})
	})

	// 2. Lihat & cari data krs_mahasiswa milik mahasiswa dengan paginasi (anti load 1 juta baris)
	mux.HandleFunc("GET /api/mahasiswa/{id_mahasiswa}/krs", func(w http.ResponseWriter, r *http.Request) {
		if !requireRole(w, r, "mahasiswa") {
			return
		}

		idMhs, err := strconv.Atoi(r.PathValue("id_mahasiswa"))
		if err != nil || idMhs <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id_mahasiswa tidak valid"})
			return
		}
		if !ensureSameMahasiswa(w, r, idMhs) {
			return
		}

		page, limit, offset := parsePagination(r)
		status := strings.TrimSpace(r.URL.Query().Get("status"))
		semesterStr := strings.TrimSpace(r.URL.Query().Get("tingkat_semester"))
		q := strings.TrimSpace(r.URL.Query().Get("q"))

		where := []string{"k.id_mahasiswa = ?"}
		var args []any
		args = append(args, idMhs)

		if status != "" {
			where = append(where, "k.status_persetujuan = ?")
			args = append(args, status)
		}
		if semesterStr != "" {
			sem, err := strconv.Atoi(semesterStr)
			if err != nil || sem <= 0 {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "parameter semester tidak valid"})
				return
			}
			where = append(where, "k.tingkat_semester = ?")
			args = append(args, sem)
		}
		if q != "" {
			where = append(where, "m.nama_matakuliah LIKE ?")
			like := "%" + q + "%"
			args = append(args, like)
		}

		whereClause := strings.Join(where, " AND ")

		var total int
		countSQL := `
			SELECT COUNT(*)
			FROM krs_mahasiswa k
			JOIN matakuliah m ON m.id_matakuliah = k.id_matakuliah
			WHERE ` + whereClause
		if err := db.QueryRow(countSQL, args...).Scan(&total); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal menghitung total data KRS"})
			return
		}

		dataSQL := `
			SELECT k.id_krs, k.id_mahasiswa, k.id_matakuliah, m.nama_matakuliah, m.jumlah_sks,
			       k.tingkat_semester, k.status_persetujuan, k.tanggal_submit
			FROM krs_mahasiswa k
			JOIN matakuliah m ON m.id_matakuliah = k.id_matakuliah
			WHERE ` + whereClause + `
			ORDER BY k.id_krs DESC
			LIMIT ? OFFSET ?
		`
		dataArgs := append(append([]any{}, args...), limit, offset)

		rows, err := db.Query(dataSQL, dataArgs...)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal mengambil data KRS"})
			return
		}
		defer rows.Close()

		var items []map[string]any
		for rows.Next() {
			var idKRS int64
			var mID, mkID, sks, sem int
			var namaMK, statusPersetujuan string
			var tglSubmit time.Time
			if err := rows.Scan(&idKRS, &mID, &mkID, &namaMK, &sks, &sem, &statusPersetujuan, &tglSubmit); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal membaca baris KRS"})
				return
			}
			items = append(items, map[string]any{
				"id_krs":             idKRS,
				"id_mahasiswa":       mID,
				"id_matakuliah":      mkID,
				"nama_matakuliah":    namaMK,
				"jumlah_sks":         sks,
				"tingkat_semester":   sem,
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

	// 3. Mahasiswa menambahkan/mengajukan mata kuliah ke krs_mahasiswa (Create)
	mux.HandleFunc("POST /api/mahasiswa/krs", func(w http.ResponseWriter, r *http.Request) {
		if !requireRole(w, r, "mahasiswa") {
			return
		}

		var req MahasiswaKRSRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "format JSON tidak valid"})
			return
		}
		if req.IDMahasiswa <= 0 || req.IDMatakuliah <= 0 || req.TingkatSemester <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id_mahasiswa, id_matakuliah, dan tingkat_semester wajib diisi dan lebih dari 0"})
			return
		}
		if !ensureSameMahasiswa(w, r, req.IDMahasiswa) {
			return
		}

		res, err := db.Exec(`
			INSERT INTO krs_mahasiswa (id_mahasiswa, id_matakuliah, tingkat_semester, status_persetujuan)
			VALUES (?, ?, ?, 'menunggu')
		`, req.IDMahasiswa, req.IDMatakuliah, req.TingkatSemester)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "gagal menambahkan KRS (cek validitas id_mahasiswa/id_matakuliah atau duplikasi)"})
			return
		}

		newID, _ := res.LastInsertId()
		writeJSON(w, http.StatusCreated, map[string]any{
			"message":            "mata kuliah berhasil diajukan ke KRS, menunggu persetujuan admin",
			"id_krs":             newID,
			"id_mahasiswa":       req.IDMahasiswa,
			"id_matakuliah":      req.IDMatakuliah,
			"tingkat_semester":   req.TingkatSemester,
			"status_persetujuan": "menunggu",
		})
	})

	// 4. Mahasiswa mengubah mata kuliah/semester pada KRS yang masih 'menunggu' (Update)
	mux.HandleFunc("PUT /api/mahasiswa/krs/{id_krs}", func(w http.ResponseWriter, r *http.Request) {
		if !requireRole(w, r, "mahasiswa") {
			return
		}

		idKRS, err := strconv.ParseInt(r.PathValue("id_krs"), 10, 64)
		if err != nil || idKRS <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id_krs tidak valid"})
			return
		}

		var req MahasiswaKRSRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "format JSON tidak valid"})
			return
		}
		if req.IDMahasiswa <= 0 || req.IDMatakuliah <= 0 || req.TingkatSemester <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id_mahasiswa, id_matakuliah, dan tingkat_semester wajib diisi dan lebih dari 0"})
			return
		}
		if !ensureSameMahasiswa(w, r, req.IDMahasiswa) {
			return
		}

		res, err := db.Exec(`
			UPDATE krs_mahasiswa
			SET id_matakuliah = ?, tingkat_semester = ?
			WHERE id_krs = ? AND id_mahasiswa = ? AND status_persetujuan = 'menunggu'
		`, req.IDMatakuliah, req.TingkatSemester, idKRS, req.IDMahasiswa)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "gagal mengubah data KRS"})
			return
		}

		affected, _ := res.RowsAffected()
		if affected == 0 {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "KRS tidak ditemukan atau sudah diproses admin (bukan status 'menunggu')"})
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"message":          "data KRS berhasil diperbarui",
			"id_krs":           idKRS,
			"id_matakuliah":    req.IDMatakuliah,
			"tingkat_semester": req.TingkatSemester,
		})
	})

	// 5. Mahasiswa membatalkan/menghapus baris KRS miliknya yang masih 'menunggu' (Delete)
	mux.HandleFunc("DELETE /api/mahasiswa/krs/{id_krs}", func(w http.ResponseWriter, r *http.Request) {
		if !requireRole(w, r, "mahasiswa") {
			return
		}

		idKRS, err := strconv.ParseInt(r.PathValue("id_krs"), 10, 64)
		if err != nil || idKRS <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id_krs tidak valid"})
			return
		}

		idMhsStr := strings.TrimSpace(r.URL.Query().Get("id_mahasiswa"))
		idMhs, err := strconv.Atoi(idMhsStr)
		if err != nil || idMhs <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "parameter query id_mahasiswa wajib diisi dan valid"})
			return
		}
		if !ensureSameMahasiswa(w, r, idMhs) {
			return
		}

		res, err := db.Exec(`
			DELETE FROM krs_mahasiswa
			WHERE id_krs = ? AND id_mahasiswa = ? AND status_persetujuan = 'menunggu'
		`, idKRS, idMhs)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal menghapus data KRS"})
			return
		}

		affected, _ := res.RowsAffected()
		if affected == 0 {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "KRS tidak ditemukan atau sudah diproses admin"})
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"message": "data KRS berhasil dibatalkan",
			"id_krs":  idKRS,
		})
	})

	// 6. Mahasiswa melihat riwayat/status pembayaran BPP
	mux.HandleFunc("GET /api/mahasiswa/{id_mahasiswa}/bpp", func(w http.ResponseWriter, r *http.Request) {
		if !requireRole(w, r, "mahasiswa") {
			return
		}

		idMhs, err := strconv.Atoi(r.PathValue("id_mahasiswa"))
		if err != nil || idMhs <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id_mahasiswa tidak valid"})
			return
		}
		if !ensureSameMahasiswa(w, r, idMhs) {
			return
		}

		page, limit, offset := parsePagination(r)

		var total int
		if err := db.QueryRow(`SELECT COUNT(*) FROM pembayaran_bpp WHERE id_mahasiswa = ?`, idMhs).Scan(&total); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal menghitung data pembayaran BPP"})
			return
		}

		rows, err := db.Query(`
			SELECT id_bayar, id_mahasiswa, tingkat_semester, total_harga, status_pembayaran, tanggal_bayar
			FROM pembayaran_bpp
			WHERE id_mahasiswa = ?
			ORDER BY id_bayar DESC
			LIMIT ? OFFSET ?
		`, idMhs, limit, offset)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal mengambil data pembayaran BPP"})
			return
		}
		defer rows.Close()

		var items []map[string]any
		for rows.Next() {
			var idBayar, mID, sem int
			var totalHarga float64
			var statusBayar string
			var tglBayar time.Time
			if err := rows.Scan(&idBayar, &mID, &sem, &totalHarga, &statusBayar, &tglBayar); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal membaca data pembayaran BPP"})
				return
			}
			items = append(items, map[string]any{
				"id_bayar":          idBayar,
				"id_mahasiswa":      mID,
				"tingkat_semester":  sem,
				"total_harga":       totalHarga,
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

	// 7. Mahasiswa melakukan/mencatat pembayaran BPP (Create)
	mux.HandleFunc("POST /api/mahasiswa/bpp", func(w http.ResponseWriter, r *http.Request) {
		if !requireRole(w, r, "mahasiswa") {
			return
		}

		var req MahasiswaBPPRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "format JSON tidak valid"})
			return
		}
		if req.IDMahasiswa <= 0 || req.TingkatSemester <= 0 || req.TotalHarga <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id_mahasiswa, tingkat_semester, dan total_harga (> 0) wajib diisi"})
			return
		}
		if !ensureSameMahasiswa(w, r, req.IDMahasiswa) {
			return
		}

		res, err := db.Exec(`
			INSERT INTO pembayaran_bpp (id_mahasiswa, tingkat_semester, total_harga, status_pembayaran)
			VALUES (?, ?, ?, 'ditunda')
		`, req.IDMahasiswa, req.TingkatSemester, req.TotalHarga)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "gagal mencatat pembayaran BPP (cek validitas id_mahasiswa atau nilai enum)"})
			return
		}

		newID, _ := res.LastInsertId()
		writeJSON(w, http.StatusCreated, map[string]any{
			"message":           "pembayaran BPP berhasil dicatat, menunggu verifikasi admin",
			"id_bayar":          newID,
			"id_mahasiswa":      req.IDMahasiswa,
			"tingkat_semester":  req.TingkatSemester,
			"total_harga":       req.TotalHarga,
			"status_pembayaran": "ditunda",
		})
	})
}

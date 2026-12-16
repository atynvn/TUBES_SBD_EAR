package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

type DosenProdiRequest struct {
	IDDosen int `json:"id_dosen"`
	IDProdi int `json:"id_prodi"`
}

type DosenMKRequest struct {
	IDDosen      int `json:"id_dosen"`
	IDMatakuliah int `json:"id_matakuliah"`
}

func registerDosenCRUDRoutes(mux *http.ServeMux, db *sql.DB) {
	ensureDosenAccess := func(w http.ResponseWriter, r *http.Request, targetID int) bool {
		actorID, err := strconv.Atoi(strings.TrimSpace(r.Header.Get("X-Dosen-ID")))
		if err != nil || actorID <= 0 || actorID != targetID {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "akses ditolak: identitas dosen tidak cocok"})
			return false
		}
		return true
	}

	// 1. Ambil daftar prodi tersedia & prodi yang sudah dipilih dosen
	mux.HandleFunc("GET /api/dosen/{id_dosen}/prodi", func(w http.ResponseWriter, r *http.Request) {
		if !requireRole(w, r, "dosen") {
			return
		}
		idDosen, err := strconv.Atoi(r.PathValue("id_dosen"))
		if err != nil || idDosen <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id_dosen tidak valid"})
			return
		}
		if !ensureDosenAccess(w, r, idDosen) {
			return
		}

		// Daftar semua prodi untuk pilihan dosen
		prodiRows, err := db.Query(`
			SELECT p.id_prodi, p.nama_prodi, f.nama_fakultas
			FROM prodi p
			JOIN fakultas f ON f.id_fakultas = p.id_fakultas
			ORDER BY p.nama_prodi ASC
		`)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal mengambil daftar prodi"})
			return
		}
		defer prodiRows.Close()

		var daftarProdi []map[string]any
		for prodiRows.Next() {
			var idProdi int
			var namaProdi, namaFakultas string
			if err := prodiRows.Scan(&idProdi, &namaProdi, &namaFakultas); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal membaca data prodi"})
				return
			}
			daftarProdi = append(daftarProdi, map[string]any{
				"id_prodi":      idProdi,
				"nama_prodi":    namaProdi,
				"nama_fakultas": namaFakultas,
			})
		}
		if err := prodiRows.Err(); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "kesalahan saat membaca iterasi data prodi"})
			return
		}

		// Daftar prodi yang sudah diampu/dipilih dosen
		assignedRows, err := db.Query(`
			SELECT dp.id_dp, dp.id_dosen, dp.id_prodi, p.nama_prodi, f.nama_fakultas
			FROM dosen_prodi dp
			JOIN prodi p ON p.id_prodi = dp.id_prodi
			JOIN fakultas f ON f.id_fakultas = p.id_fakultas
			WHERE dp.id_dosen = ?
			ORDER BY dp.id_dp DESC
		`, idDosen)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal mengambil prodi dosen"})
			return
		}
		defer assignedRows.Close()

		var prodiDosen []map[string]any
		for assignedRows.Next() {
			var idDP, dID, pID int
			var namaProdi, namaFakultas string
			if err := assignedRows.Scan(&idDP, &dID, &pID, &namaProdi, &namaFakultas); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal membaca prodi dosen"})
				return
			}
			prodiDosen = append(prodiDosen, map[string]any{
				"id_dp":         idDP,
				"id_dosen":      dID,
				"id_prodi":      pID,
				"nama_prodi":    namaProdi,
				"nama_fakultas": namaFakultas,
			})
		}
		if err := assignedRows.Err(); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "kesalahan saat membaca iterasi prodi dosen"})
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"id_dosen":     idDosen,
			"prodi_dosen":  prodiDosen,
			"daftar_prodi": daftarProdi,
		})
	})

	// 2. Pilih / tambahkan prodi yang diajar dosen (Create)
	mux.HandleFunc("POST /api/dosen/prodi", func(w http.ResponseWriter, r *http.Request) {
		if !requireRole(w, r, "dosen") {
			return
		}
		var req DosenProdiRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "format JSON tidak valid"})
			return
		}
		if req.IDDosen <= 0 || req.IDProdi <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id_dosen dan id_prodi wajib diisi dan lebih dari 0"})
			return
		}
		if !ensureDosenAccess(w, r, req.IDDosen) {
			return
		}

		res, err := db.Exec(`
			INSERT INTO dosen_prodi (id_dosen, id_prodi)
			VALUES (?, ?)
		`, req.IDDosen, req.IDProdi)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "gagal menambahkan prodi dosen (cek validitas id_dosen/id_prodi atau duplikasi)"})
			return
		}

		newID, _ := res.LastInsertId()
		writeJSON(w, http.StatusCreated, map[string]any{
			"message":  "prodi berhasil ditambahkan ke dosen",
			"id_dp":    newID,
			"id_dosen": req.IDDosen,
			"id_prodi": req.IDProdi,
		})
	})

	// 3. Ubah prodi pada pilihan dosen tertentu (Update)
	mux.HandleFunc("PUT /api/dosen/prodi/{id}", func(w http.ResponseWriter, r *http.Request) {
		if !requireRole(w, r, "dosen") {
			return
		}
		idDP, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || idDP <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id_dp tidak valid"})
			return
		}
		idDosen, err := strconv.Atoi(strings.TrimSpace(r.Header.Get("X-Dosen-ID")))
		if err != nil || idDosen <= 0 {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "akses ditolak: identitas dosen wajib disertakan"})
			return
		}

		var req DosenProdiRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "format JSON tidak valid"})
			return
		}
		if req.IDProdi <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id_prodi wajib diisi dan lebih dari 0"})
			return
		}

		res, err := db.Exec(`
			UPDATE dosen_prodi
			SET id_prodi = ?
			WHERE id_dp = ? AND id_dosen = ?
		`, req.IDProdi, idDP, idDosen)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "gagal mengubah prodi dosen"})
			return
		}

		affected, _ := res.RowsAffected()
		if affected == 0 {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "data dosen_prodi tidak ditemukan"})
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"message":  "prodi dosen berhasil diperbarui",
			"id_dp":    idDP,
			"id_prodi": req.IDProdi,
		})
	})

	// 4. Lepas / hapus pilihan prodi dosen (Delete)
	mux.HandleFunc("DELETE /api/dosen/prodi/{id}", func(w http.ResponseWriter, r *http.Request) {
		if !requireRole(w, r, "dosen") {
			return
		}
		idDP, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || idDP <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id_dp tidak valid"})
			return
		}
		idDosen, err := strconv.Atoi(strings.TrimSpace(r.Header.Get("X-Dosen-ID")))
		if err != nil || idDosen <= 0 {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "akses ditolak: identitas dosen wajib disertakan"})
			return
		}

		res, err := db.Exec(`DELETE FROM dosen_prodi WHERE id_dp = ? AND id_dosen = ?`, idDP, idDosen)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal menghapus prodi dosen"})
			return
		}

		affected, _ := res.RowsAffected()
		if affected == 0 {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "data dosen_prodi tidak ditemukan"})
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"message": "prodi dosen berhasil dihapus",
			"id_dp":   idDP,
		})
	})

	// 5. Ambil daftar mata kuliah & mata kuliah yang diampu dosen
	mux.HandleFunc("GET /api/dosen/{id_dosen}/matakuliah", func(w http.ResponseWriter, r *http.Request) {
		if !requireRole(w, r, "dosen") {
			return
		}
		idDosen, err := strconv.Atoi(r.PathValue("id_dosen"))
		if err != nil || idDosen <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id_dosen tidak valid"})
			return
		}
		if !ensureDosenAccess(w, r, idDosen) {
			return
		}

		search := strings.TrimSpace(r.URL.Query().Get("q"))
		mkQuery := `
			SELECT id_matakuliah, nama_matakuliah, jumlah_sks
			FROM matakuliah
		`
		var mkArgs []any
		if search != "" {
			mkQuery += ` WHERE nama_matakuliah LIKE ?`
			likeVal := "%" + search + "%"
			mkArgs = append(mkArgs, likeVal)
		}
		mkQuery += ` ORDER BY id_matakuliah ASC LIMIT 100`

		mkRows, err := db.Query(mkQuery, mkArgs...)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal mengambil daftar mata kuliah"})
			return
		}
		defer mkRows.Close()

		var daftarMK []map[string]any
		for mkRows.Next() {
			var idMK, sks int
			var namaMK string
			if err := mkRows.Scan(&idMK, &namaMK, &sks); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal membaca data mata kuliah"})
				return
			}
			daftarMK = append(daftarMK, map[string]any{
				"id_matakuliah":   idMK,
				"nama_matakuliah": namaMK,
				"jumlah_sks":      sks,
			})
		}
		if err := mkRows.Err(); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "kesalahan saat membaca iterasi mata kuliah"})
			return
		}

		ampRows, err := db.Query(`
			SELECT dp.id_pengampu, dp.id_dosen, dp.id_matakuliah, m.nama_matakuliah, m.jumlah_sks
			FROM dosen_pengampu_mk dp
			JOIN matakuliah m ON m.id_matakuliah = dp.id_matakuliah
			WHERE dp.id_dosen = ?
			ORDER BY dp.id_pengampu DESC
		`, idDosen)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal mengambil mata kuliah yang diampu"})
			return
		}
		defer ampRows.Close()

		var mkDiampu []map[string]any
		for ampRows.Next() {
			var idAmp, dID, mkID, sks int
			var namaMK string
			if err := ampRows.Scan(&idAmp, &dID, &mkID, &namaMK, &sks); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal membaca mata kuliah yang diampu"})
				return
			}
			mkDiampu = append(mkDiampu, map[string]any{
				"id_pengampu":     idAmp,
				"id_dosen":        dID,
				"id_matakuliah":   mkID,
				"nama_matakuliah": namaMK,
				"jumlah_sks":      sks,
			})
		}
		if err := ampRows.Err(); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "kesalahan saat membaca iterasi mata kuliah ampu"})
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"id_dosen":          idDosen,
			"mk_diampu":         mkDiampu,
			"daftar_matakuliah": daftarMK,
		})
	})

	// 6. Pilih / tambahkan mata kuliah yang diampu dosen (Create)
	mux.HandleFunc("POST /api/dosen/matakuliah", func(w http.ResponseWriter, r *http.Request) {
		if !requireRole(w, r, "dosen") {
			return
		}
		var req DosenMKRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "format JSON tidak valid"})
			return
		}
		if req.IDDosen <= 0 || req.IDMatakuliah <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id_dosen dan id_matakuliah wajib diisi dan lebih dari 0"})
			return
		}
		if !ensureDosenAccess(w, r, req.IDDosen) {
			return
		}

		res, err := db.Exec(`
			INSERT INTO dosen_pengampu_mk (id_dosen, id_matakuliah)
			VALUES (?, ?)
		`, req.IDDosen, req.IDMatakuliah)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "gagal menambahkan mata kuliah ampu (cek validitas id_dosen/id_matakuliah atau duplikasi)"})
			return
		}

		newID, _ := res.LastInsertId()
		writeJSON(w, http.StatusCreated, map[string]any{
			"message":       "mata kuliah berhasil ditambahkan ke dosen",
			"id_pengampu":   newID,
			"id_dosen":      req.IDDosen,
			"id_matakuliah": req.IDMatakuliah,
		})
	})

	// 7. Ubah mata kuliah yang diampu dosen (Update)
	mux.HandleFunc("PUT /api/dosen/matakuliah/{id}", func(w http.ResponseWriter, r *http.Request) {
		if !requireRole(w, r, "dosen") {
			return
		}
		idAmp, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || idAmp <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id_pengampu tidak valid"})
			return
		}
		idDosen, err := strconv.Atoi(strings.TrimSpace(r.Header.Get("X-Dosen-ID")))
		if err != nil || idDosen <= 0 {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "akses ditolak: identitas dosen wajib disertakan"})
			return
		}

		var req DosenMKRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "format JSON tidak valid"})
			return
		}
		if req.IDMatakuliah <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id_matakuliah wajib diisi dan lebih dari 0"})
			return
		}

		res, err := db.Exec(`
			UPDATE dosen_pengampu_mk
			SET id_matakuliah = ?
			WHERE id_pengampu = ? AND id_dosen = ?
		`, req.IDMatakuliah, idAmp, idDosen)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "gagal mengubah mata kuliah ampu"})
			return
		}

		affected, _ := res.RowsAffected()
		if affected == 0 {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "data dosen_pengampu_mk tidak ditemukan"})
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"message":       "mata kuliah ampu berhasil diperbarui",
			"id_pengampu":   idAmp,
			"id_matakuliah": req.IDMatakuliah,
		})
	})

	// 8. Lepas / hapus mata kuliah yang diampu dosen (Delete)
	mux.HandleFunc("DELETE /api/dosen/matakuliah/{id}", func(w http.ResponseWriter, r *http.Request) {
		if !requireRole(w, r, "dosen") {
			return
		}
		idAmp, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || idAmp <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id_pengampu tidak valid"})
			return
		}
		idDosen, err := strconv.Atoi(strings.TrimSpace(r.Header.Get("X-Dosen-ID")))
		if err != nil || idDosen <= 0 {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "akses ditolak: identitas dosen wajib disertakan"})
			return
		}

		res, err := db.Exec(`DELETE FROM dosen_pengampu_mk WHERE id_pengampu = ? AND id_dosen = ?`, idAmp, idDosen)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal menghapus mata kuliah ampu"})
			return
		}

		affected, _ := res.RowsAffected()
		if affected == 0 {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "data dosen_pengampu_mk tidak ditemukan"})
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"message":     "mata kuliah ampu berhasil dihapus",
			"id_pengampu": idAmp,
		})
	})
}

func requireRole(w http.ResponseWriter, r *http.Request, allowedRoles ...string) bool {
	role := strings.ToLower(strings.TrimSpace(r.Header.Get("X-User-Role")))
	for _, allowed := range allowedRoles {
		if role == strings.ToLower(allowed) {
			return true
		}
	}
	writeJSON(w, http.StatusForbidden, map[string]string{
		"error": "akses ditolak: fitur ini khusus untuk role yang diizinkan",
	})
	return false
}

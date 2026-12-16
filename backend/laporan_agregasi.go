package main

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func registerLaporanAgregasiRoutes(mux *http.ServeMux, db *sql.DB) {
	// Daftar prodi untuk dropdown pemilihan prodi pada laporan dosen
	mux.HandleFunc("GET /api/laporan/prodi", func(w http.ResponseWriter, r *http.Request) {
		if !requireRole(w, r, "dosen") {
			return
		}

		rows, err := db.Query(`
			SELECT p.id_prodi, p.nama_prodi, f.nama_fakultas
			FROM prodi p
			JOIN fakultas f ON f.id_fakultas = p.id_fakultas
			ORDER BY p.nama_prodi ASC
		`)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal mengambil daftar prodi"})
			return
		}
		defer rows.Close()

		var items []map[string]any
		for rows.Next() {
			var idProdi int
			var namaProdi, namaFakultas string
			if err := rows.Scan(&idProdi, &namaProdi, &namaFakultas); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal membaca data prodi"})
				return
			}
			items = append(items, map[string]any{
				"id_prodi":      idProdi,
				"nama_prodi":    namaProdi,
				"nama_fakultas": namaFakultas,
			})
		}
		if err := rows.Err(); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "kesalahan iterasi data prodi"})
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"data": items,
		})
	})

	// 1. Laporan Mahasiswa: pembayaran BPP yang 'lunas' saja + agregasi total nominal & jumlah per bulan
	mux.HandleFunc("GET /api/mahasiswa/{id_mahasiswa}/laporan/bpp-lunas", func(w http.ResponseWriter, r *http.Request) {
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
		bulan := strings.TrimSpace(r.URL.Query().Get("bulan")) // opsional: YYYY-MM

		where := []string{"id_mahasiswa = ?", "status_pembayaran = 'lunas'"}
		var args []any
		args = append(args, idMhs)

		if bulan != "" {
			where = append(where, "DATE_FORMAT(tanggal_bayar, '%Y-%m') = ?")
			args = append(args, bulan)
		}

		whereClause := strings.Join(where, " AND ")

		// Agregasi per bulan
		summaryRows, err := db.Query(`
			SELECT DATE_FORMAT(tanggal_bayar, '%Y-%m') AS bulan,
			       COUNT(*) AS jumlah_transaksi,
			       COALESCE(SUM(total_harga), 0) AS total_nominal
			FROM pembayaran_bpp
			WHERE `+whereClause+`
			GROUP BY DATE_FORMAT(tanggal_bayar, '%Y-%m')
			ORDER BY bulan DESC
		`, args...)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal menghitung agregasi BPP lunas per bulan"})
			return
		}
		defer summaryRows.Close()

		var perBulan []map[string]any
		var grandTotalNominal float64
		var grandTotalTransaksi int
		for summaryRows.Next() {
			var bln string
			var jml int
			var totalNom float64
			if err := summaryRows.Scan(&bln, &jml, &totalNom); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal membaca agregasi BPP lunas"})
				return
			}
			grandTotalNominal += totalNom
			grandTotalTransaksi += jml
			perBulan = append(perBulan, map[string]any{
				"bulan":            bln,
				"jumlah_transaksi": jml,
				"total_nominal":    totalNom,
			})
		}
		if err := summaryRows.Err(); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "kesalahan iterasi agregasi BPP lunas"})
			return
		}

		// Daftar rincian BPP lunas terpaginasi
		dataRows, err := db.Query(`
			SELECT id_bayar, tingkat_semester, total_harga, status_pembayaran, tanggal_bayar
			FROM pembayaran_bpp
			WHERE `+whereClause+`
			ORDER BY tanggal_bayar DESC, id_bayar DESC
			LIMIT ? OFFSET ?
		`, append(append([]any{}, args...), limit, offset)...)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal mengambil rincian BPP lunas"})
			return
		}
		defer dataRows.Close()

		var items []map[string]any
		for dataRows.Next() {
			var idBayar, sem int
			var totalHarga float64
			var statusBayar string
			var tglBayar time.Time
			if err := dataRows.Scan(&idBayar, &sem, &totalHarga, &statusBayar, &tglBayar); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal membaca baris BPP lunas"})
				return
			}
			items = append(items, map[string]any{
				"id_bayar":          idBayar,
				"tingkat_semester":  sem,
				"total_harga":       totalHarga,
				"status_pembayaran": statusBayar,
				"tanggal_bayar":     tglBayar,
			})
		}
		if err := dataRows.Err(); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "kesalahan iterasi rincian BPP lunas"})
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"page":                page,
			"limit":               limit,
			"total":               grandTotalTransaksi,
			"grand_total_nominal": grandTotalNominal,
			"ringkasan_per_bulan": perBulan,
			"data":                items,
		})
	})

	// 2. Laporan Admin: pembayaran BPP 'ditunda' dan 'gagal' + agregasi per bulan + paginasi
	mux.HandleFunc("GET /api/admin/laporan/bpp-tertunggak", func(w http.ResponseWriter, r *http.Request) {
		if !requireRole(w, r, "admin") {
			return
		}

		page, limit, offset := parsePagination(r)
		status := strings.TrimSpace(r.URL.Query().Get("status")) // opsional: ditunda | gagal
		bulan := strings.TrimSpace(r.URL.Query().Get("bulan"))   // opsional: YYYY-MM
		q := strings.TrimSpace(r.URL.Query().Get("q"))

		var where []string
		var args []any

		if status != "" {
			if status != "ditunda" && status != "gagal" {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "parameter status harus 'ditunda' atau 'gagal'"})
				return
			}
			where = append(where, "b.status_pembayaran = ?")
			args = append(args, status)
		} else {
			where = append(where, "b.status_pembayaran IN ('ditunda', 'gagal')")
		}

		if bulan != "" {
			where = append(where, "DATE_FORMAT(b.tanggal_bayar, '%Y-%m') = ?")
			args = append(args, bulan)
		}
		if q != "" {
			where = append(where, "(m.nim LIKE ? OR m.nama_lengkap LIKE ?)")
			like := "%" + q + "%"
			args = append(args, like, like)
		}

		whereClause := strings.Join(where, " AND ")

		// Agregasi per bulan
		summaryRows, err := db.Query(`
			SELECT DATE_FORMAT(b.tanggal_bayar, '%Y-%m') AS bulan,
			       COUNT(*) AS jumlah_transaksi,
			       COALESCE(SUM(b.total_harga), 0) AS total_nominal
			FROM pembayaran_bpp b
			JOIN mahasiswa m ON m.id_mahasiswa = b.id_mahasiswa
			WHERE `+whereClause+`
			GROUP BY DATE_FORMAT(b.tanggal_bayar, '%Y-%m')
			ORDER BY bulan DESC
		`, args...)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal menghitung agregasi BPP tertunggak"})
			return
		}
		defer summaryRows.Close()

		var perBulan []map[string]any
		var grandTotalNominal float64
		var grandTotalTransaksi int
		for summaryRows.Next() {
			var bln string
			var jml int
			var totalNom float64
			if err := summaryRows.Scan(&bln, &jml, &totalNom); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal membaca agregasi BPP tertunggak"})
				return
			}
			grandTotalNominal += totalNom
			grandTotalTransaksi += jml
			perBulan = append(perBulan, map[string]any{
				"bulan":            bln,
				"jumlah_transaksi": jml,
				"total_nominal":    totalNom,
			})
		}
		if err := summaryRows.Err(); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "kesalahan iterasi agregasi BPP tertunggak"})
			return
		}

		// Daftar rincian terpaginasi
		dataRows, err := db.Query(`
			SELECT b.id_bayar, b.id_mahasiswa, m.nim, m.nama_lengkap,
			       b.tingkat_semester, b.total_harga, b.status_pembayaran, b.tanggal_bayar
			FROM pembayaran_bpp b
			JOIN mahasiswa m ON m.id_mahasiswa = b.id_mahasiswa
			WHERE `+whereClause+`
			ORDER BY b.tanggal_bayar DESC, b.id_bayar DESC
			LIMIT ? OFFSET ?
		`, append(append([]any{}, args...), limit, offset)...)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal mengambil rincian BPP tertunggak"})
			return
		}
		defer dataRows.Close()

		var items []map[string]any
		for dataRows.Next() {
			var idBayar, idMhs, sem int
			var totalHarga float64
			var nim, namaMhs, statusBayar string
			var tglBayar time.Time
			if err := dataRows.Scan(&idBayar, &idMhs, &nim, &namaMhs, &sem, &totalHarga, &statusBayar, &tglBayar); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal membaca baris BPP tertunggak"})
				return
			}
			items = append(items, map[string]any{
				"id_bayar":          idBayar,
				"id_mahasiswa":      idMhs,
				"nim":               nim,
				"nama_lengkap":      namaMhs,
				"tingkat_semester":  sem,
				"total_harga":       totalHarga,
				"status_pembayaran": statusBayar,
				"tanggal_bayar":     tglBayar,
			})
		}
		if err := dataRows.Err(); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "kesalahan iterasi rincian BPP tertunggak"})
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"page":                page,
			"limit":               limit,
			"total":               grandTotalTransaksi,
			"grand_total_nominal": grandTotalNominal,
			"ringkasan_per_bulan": perBulan,
			"data":                items,
		})
	})

	// 3. Laporan Dosen: 10 mahasiswa IPK tertinggi per prodi terpilih (hanya nama_lengkap, nim, ipk)
	mux.HandleFunc("GET /api/dosen/laporan/top10-ipk", func(w http.ResponseWriter, r *http.Request) {
		if !requireRole(w, r, "dosen") {
			return
		}

		idProdiStr := strings.TrimSpace(r.URL.Query().Get("id_prodi"))
		idProdi, err := strconv.Atoi(idProdiStr)
		if err != nil || idProdi <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "parameter query id_prodi wajib diisi dan valid"})
			return
		}

		rows, err := db.Query(`
			SELECT nama_lengkap, nim, ipk
			FROM mahasiswa
			WHERE id_prodi = ?
			ORDER BY ipk DESC, nama_lengkap ASC
			LIMIT 10
		`, idProdi)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal mengambil top 10 IPK mahasiswa"})
			return
		}
		defer rows.Close()

		var items []map[string]any
		for rows.Next() {
			var namaLengkap, nim string
			var ipk sql.NullFloat64
			if err := rows.Scan(&namaLengkap, &nim, &ipk); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal membaca data IPK mahasiswa"})
				return
			}
			var nilaiIPK any
			if ipk.Valid {
				nilaiIPK = ipk.Float64
			}
			items = append(items, map[string]any{
				"nama_lengkap": namaLengkap,
				"nim":          nim,
				"ipk":          nilaiIPK,
			})
		}
		if err := rows.Err(); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "kesalahan iterasi top 10 IPK"})
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"id_prodi": idProdi,
			"data":     items,
		})
	})
}

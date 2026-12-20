// Package httpx berisi helper HTTP yang dipakai semua handler:
// kirim JSON, baca JSON, dan pesan error.
package httpx

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

// JSON mengirim v sebagai JSON dengan kode status tertentu.
func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// Error mengirim {"error": pesan}.
func Error(w http.ResponseWriter, status int, pesan string) {
	JSON(w, status, map[string]string{"error": pesan})
}

// ServerError mencatat detail error di log server, tetapi ke klien hanya pesan umum.
func ServerError(w http.ResponseWriter, err error) {
	log.Printf("ERROR: %v", err)
	Error(w, http.StatusInternalServerError, "terjadi kesalahan di server")
}

// ReadJSON membaca body JSON (maks 1 MB, field tak dikenal ditolak).
func ReadJSON(r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(nil, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return errors.New("body JSON tidak valid")
	}
	return nil
}

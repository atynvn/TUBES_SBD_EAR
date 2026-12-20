// Package database: koneksi MySQL dan query bersama.
package database

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"backend/internal/config"

	"github.com/go-sql-driver/mysql"
)

func Open(c config.Config) (*sql.DB, error) {
	cfg := mysql.NewConfig()
	cfg.User = c.DBUser
	cfg.Passwd = c.DBPassword
	cfg.Net = "tcp"
	cfg.Addr = c.DBHost + ":" + c.DBPort
	cfg.DBName = c.DBName
	cfg.ParseTime = true
	cfg.Loc = time.Local
	cfg.Params = map[string]string{"charset": "utf8mb4"}

	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		return nil, err
	}
	// Pool koneksi (dicatat untuk laporan JMeter Tahap 4)
	db.SetMaxOpenConns(c.DBMaxOpen)
	db.SetMaxIdleConns(c.DBMaxOpen)
	db.SetConnMaxLifetime(5 * time.Minute)
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("gagal terhubung ke MySQL: %w", err)
	}
	return db, nil
}

// MySQLCode mengembalikan nomor error MySQL (0 bila bukan error MySQL).
func MySQLCode(err error) uint16 {
	var me *mysql.MySQLError
	if errors.As(err, &me) {
		return me.Number
	}
	return 0
}

type Periode struct {
	ID            int    `json:"id_periode"`
	TahunAkademik string `json:"tahun_akademik"`
	Semester      string `json:"semester"`
}

// PeriodeAktif membaca periode dengan status_periode = 'aktif'.
func PeriodeAktif(q interface {
	QueryRow(string, ...any) *sql.Row
}) (Periode, error) {
	var p Periode
	err := q.QueryRow(`SELECT id_periode, tahun_akademik, semester FROM periode_akademik
		WHERE status_periode = 'aktif' ORDER BY id_periode DESC LIMIT 1`).
		Scan(&p.ID, &p.TahunAkademik, &p.Semester)
	return p, err
}

// InsertLog menulis satu baris log_audit (siapa, kapan, apa).
func InsertLog(tx *sql.Tx, tabel, aksi string, idUser int64, sebelum, sesudah any) error {
	enc := func(v any) any {
		if v == nil {
			return nil
		}
		b, _ := json.Marshal(v)
		return string(b)
	}
	_, err := tx.Exec(`INSERT INTO log_audit (nama_tabel, aksi, data_sebelum, data_sesudah, id_user)
		VALUES (?, ?, ?, ?, ?)`, tabel, aksi, enc(sebelum), enc(sesudah), idUser)
	return err
}

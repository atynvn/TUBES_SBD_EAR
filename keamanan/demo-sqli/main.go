// Demo SQL Injection untuk BAB VII (7.9). HANYA untuk lingkungan lokal, terpisah dari website.
// /rentan menggabung input ke query. /aman memakai prepared statement + bcrypt.
package main

import (
	"database/sql"
	"errors"
	"html/template"
	"log"
	"net/http"
	"os"
	"regexp"

	"github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
)

var db *sql.DB
var usernameRe = regexp.MustCompile(`^[a-z0-9._]{3,50}$`)

type hasil struct {
	Versi, Username, Query, Pesan, Validasi string
	Berhasil                                bool
}

// RENTAN: input digabung langsung ke teks query
func rentan(w http.ResponseWriter, r *http.Request) {
	u, p := r.FormValue("username"), r.FormValue("password")
	q := "SELECT username, role FROM users WHERE username = '" + u + "' AND password = '" + p + "'"
	h := hasil{Versi: "RENTAN", Username: u, Query: q}
	var nama, role string
	switch err := db.QueryRow(q).Scan(&nama, &role); {
	case errors.Is(err, sql.ErrNoRows):
		h.Pesan = "Login gagal: username atau password salah"
	case err != nil:
		h.Pesan = "Error MySQL: " + err.Error()
	default:
		h.Berhasil, h.Pesan = true, "Login BERHASIL sebagai "+nama+" (role "+role+")"
	}
	tampil(w, h)
}

// AMAN: input dikirim terpisah sebagai parameter, kata sandi dicocokkan dengan bcrypt
func aman(w http.ResponseWriter, r *http.Request) {
	u, p := r.FormValue("username"), r.FormValue("password")
	q := "SELECT username, role, password FROM users WHERE username = ?"
	h := hasil{Versi: "AMAN", Username: u, Query: q, Validasi: "format username sesuai"}
	if !usernameRe.MatchString(u) {
		h.Validasi = "format username tidak sesuai (hanya huruf kecil, angka, titik, garis bawah)"
	}
	// Demo tetap menjalankan query walau validasi gagal, supaya terlihat prepared statement
	// sendirian sudah menggagalkan serangan.
	stmt, err := db.Prepare(q)
	if err != nil {
		h.Pesan = "Error MySQL: " + err.Error()
		tampil(w, h)
		return
	}
	defer stmt.Close()
	var nama, role string
	var hash sql.NullString
	err = stmt.QueryRow(u).Scan(&nama, &role, &hash)
	if err == nil {
		err = bcrypt.CompareHashAndPassword([]byte(hash.String), []byte(p))
	}
	h.Pesan = "Login gagal: username atau password salah"
	if err == nil {
		h.Berhasil, h.Pesan = true, "Login BERHASIL sebagai "+nama+" (role "+role+")"
	}
	tampil(w, h)
}

func tampil(w http.ResponseWriter, h hasil) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := halaman.Execute(w, h); err != nil {
		log.Print(err)
	}
}

func main() {
	cfg := mysql.NewConfig()
	cfg.User, cfg.Passwd = "siakad_app", os.Getenv("DB_PASSWORD")
	cfg.Net, cfg.Addr, cfg.DBName = "tcp", os.Getenv("DB_HOST")+":3306", "perkuliahan"
	var err error
	if db, err = sql.Open("mysql", cfg.FormatDSN()); err != nil {
		log.Fatal(err)
	}
	http.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) { tampil(w, hasil{}) })
	http.HandleFunc("POST /rentan", rentan)
	http.HandleFunc("POST /aman", aman)
	log.Print("Demo SQL Injection di http://localhost:8090")
	log.Fatal(http.ListenAndServe(":8090", nil))
}

var halaman = template.Must(template.New("h").Parse(`<!DOCTYPE html><html lang="id"><meta charset="utf-8">
<title>Demo SQL Injection</title><style>
body{font:16px system-ui;max-width:900px;margin:32px auto;padding:0 16px;color:#1f2937}
.dua{display:grid;grid-template-columns:1fr 1fr;gap:20px}form{border:1px solid #cbd5e1;border-radius:8px;padding:18px}
h1{font-size:24px}h2{font-size:18px;margin-top:0}input{width:100%;box-sizing:border-box;padding:8px;margin:4px 0 12px;font:15px monospace}
button{padding:8px 18px;font-size:15px}pre{background:#f1f5f9;padding:12px;white-space:pre-wrap;border-radius:6px}
.hasil{border-radius:8px;padding:4px 18px 12px;margin-top:20px;border:2px solid #64748b}.pesan{font-size:18px;font-weight:600}
</style><h1>Demo SQL Injection (hanya lokal)</h1><div class="dua">
<form method="post" action="/rentan" autocomplete="off"><h2>Versi rentan: input digabung ke query</h2>
Username<input name="username" value="' OR '1'='1' -- ">Password<input name="password" value="asal"><button>Login versi rentan</button></form>
<form method="post" action="/aman" autocomplete="off"><h2>Versi aman: prepared statement</h2>
Username<input name="username" value="' OR '1'='1' -- ">Password<input name="password" value="asal"><button>Login versi aman</button></form></div>
{{if .Versi}}<div class="hasil"><h2 style="margin-top:12px">Hasil versi {{.Versi}}</h2>Input username:<pre>{{.Username}}</pre>
Query yang dikirim ke MySQL:<pre>{{.Query}}</pre>{{if .Validasi}}<p>Validasi input: {{.Validasi}}</p>{{end}}
<div class="pesan">{{.Pesan}}</div></div>{{end}}</html>`))

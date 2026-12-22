# Backend Go — Website Perkuliahan (Tugas Besar SBD)

REST API (JSON) untuk 3 role: **mahasiswa**, **dosen**, **admin**, mengikuti *Design UI Tubes SBD.pdf* dan database `perkuliahan` (schema.sql + skrip_generator.py).

Teknologi: Go 1.22+, `net/http` standar, `go-sql-driver/mysql`, JWT (HS256), bcrypt.

## Struktur folder

```
backend/
├── go.mod, go.sum          # daftar modul & library (wajib ada)
├── main.go                 # titik masuk: config -> DB -> route -> server
├── .env.example, .dockerignore, Dockerfile, README.md
└── internal/
    ├── config/              # baca environment variable
    │   ├── config.go
    │   └── dotenv.go        #   baca file .env otomatis
    ├── database/db.go       # koneksi MySQL, periode aktif, tulis log_audit
    ├── httpx/               # helper HTTP
    │   ├── response.go      #   kirim/baca JSON, pesan error
    │   └── query.go         #   paginasi, LIKE escape, penyusun WHERE
    ├── middleware/          # dijalankan sebelum handler
    │   ├── auth.go          #   token JWT + cek role
    │   ├── cors.go
    │   └── logger.go
    └── handler/             # endpoint API per role
        ├── handler.go       #   struct App + tarif BPP + /api/health
        ├── routes.go        #   daftar semua URL
        ├── auth.go          #   halaman 1 (login, buat password)
        ├── umum.go          #   /api/prodi, /api/periode
        ├── mahasiswa.go     #   halaman 2-4
        ├── dosen.go         #   halaman 5-7
        └── admin.go         #   halaman 8-11
```

Nama modul di `go.mod` adalah `backend`, jadi import di dalam kode berbentuk `backend/internal/...`. Jangan ubah nama itu tanpa mengubah semua import.

## 1. Persiapan database (sekali saja)

Jalankan di phpMyAdmin (tab SQL) sebagai root:

1. `database/tambah_indeks.sql` — menambah indeks `idx_detail_krs_status` (mempercepat halaman Persetujuan KRS admin). Kalau kamu import ulang `schema.sql` versi terbaru, indeks ini sudah ada.
2. `database/app_user.sql` — membuat user MySQL `siakad_app` dengan hak minimum (least privilege). **Ganti dulu password `GantiPasswordIni#2026`** di file itu. Backend tidak boleh memakai root.

## 2. Menjalankan

### Cara A: langsung di laptop (MySQL milikmu sendiri)

1. Salin `.env.example` menjadi `.env` di folder `backend/`, lalu isi `DB_PASSWORD` (password `siakad_app` dari `app_user.sql`) dan `JWT_SECRET` (string acak minimal 16 karakter).
2. Jalankan:

```bash
cd backend
go run .
```

Backend membaca `.env` otomatis, jadi tidak perlu mengetik `$env:...` lagi. File `.env` sudah ada di `.gitignore`, jadi password tidak ikut ter-commit. Variabel yang diset lewat `$env:` / Docker tetap diutamakan dibanding isi `.env`.

Server jalan di `http://localhost:8080`. Cek: `GET /api/health`.

### Cara B: semua dengan Docker (satu perintah)

Lihat `docker-compose.yml` di folder utama proyek. Ringkasnya:

```bash
copy .env.example .env      # di folder utama (sejajar docker-compose.yml), lalu isi
docker compose up -d --build
```

MySQL (port 3307), backend (8080), dan frontend (http://localhost:3000) akan berjalan. Database di container masih kosong; isi dengan generator:

```bash
python database/generator/skrip_generator.py --port 3307 --user root --password <MYSQL_ROOT_PASSWORD>
```

## 3. Akun uji (dari skrip_generator.py)

| Role | Username | Password |
|---|---|---|
| Admin | `admin001` … `admin020` | `sandi123` |
| Dosen | `d001` … `d245` | `sandi123` |
| Mahasiswa | NIM 10 digit (lihat tabel `mahasiswa`) | `sandi123` |

Sebagian mahasiswa angkatan 2026 belum punya password (NULL). Login mereka dijawab `403 {"perlu_buat_password": true}` dan frontend mengarahkan ke `POST /api/buat-password`.

## 4. Autentikasi

`POST /api/login` → `{"token": "...", "role": "...", "nama": "...", "kedaluwarsa": "..."}`. Kirim token di setiap request berikutnya:

```
Authorization: Bearer <token>
```

Token berlaku 8 jam. Role yang salah → 403, token tidak ada/salah → 401.

## 5. Daftar endpoint per halaman UI

Daftar yang berhalaman memakai `?page=` dan menjawab `{data, page, size, total, total_pages}`.

| Halaman UI | Method & path | Keterangan |
|---|---|---|
| 1 Login | `POST /api/login` | `{username, password}` |
| 1 Login (akun baru) | `POST /api/buat-password` | `{username, password, konfirmasi}`, min. 8 karakter, hanya jika password masih kosong |
| Semua | `GET /api/me`, `GET /api/prodi`, `GET /api/periode` | data profil & dropdown |
| 2 Mhs – Isi KRS | `GET /api/mahasiswa/kelas?q=&prodi=&page=` | kelas periode aktif + sisa kuota (8 per halaman) |
| | `GET /api/mahasiswa/krs` | KRS saya + status tiap MK |
| | `POST /api/mahasiswa/krs` | `{"kelas":[id_pengampu,...]}` — **transaksi multi-tabel** (krs, detail_krs, log_audit) |
| 3 Mhs – Pembayaran BPP | `GET /api/mahasiswa/tagihan?periode=` | total BPP, sudah dibayar, sisa |
| | `POST /api/mahasiswa/pembayaran` | `{id_periode, total_harga, metode}` → status `ditunda` |
| | `GET /api/mahasiswa/pembayaran` | riwayat pembayaran |
| | `DELETE /api/mahasiswa/pembayaran/{id}` | batalkan pembayaran sendiri yang masih `ditunda` (**D** pada CRUD `pembayaran_bpp`) |
| 4 Mhs – Laporan BPP | `GET /api/mahasiswa/laporan-bpp` | pembayaran lunas + total per bulan |
| 5 Dosen – Pilih Prodi | `GET /api/dosen/prodi` | semua prodi + flag `dipilih` |
| | `PUT /api/dosen/prodi/{id}` / `DELETE /api/dosen/prodi/{id}` | pilih / batal pilih |
| 6 Dosen – Pilih MK | `GET /api/dosen/kelas?page=` | kelas prodi pilihan, kolom `aksi` = `ampu`/`lepas` |
| | `POST /api/dosen/kelas/{id}/ampu` / `.../lepas` | ambil alih / kembalikan kelas |
| 7 Dosen – Top 10 IPK | `GET /api/dosen/top-ipk?prodi=` | laporan 10 IPK tertinggi |
| 8 Admin – Persetujuan KRS | `GET /api/admin/krs?q=&status=&periode=&page=` | **search + filter + paginasi tabel 1 juta baris** (q = NIM/nama/MK) |
| | `PATCH /api/admin/krs/{id}` | `{"status":"disetujui"\|"ditolak"}` |
| 9 Admin – Status Pembayaran | `GET /api/admin/pembayaran?q=&status=&periode=&page=` | |
| | `PATCH /api/admin/pembayaran/{id}` | `{"status":"ditunda"\|"lunas"\|"gagal"}` |
| 10 Admin – Kelola Akun | `GET /api/admin/akun?q=&page=` | **CRUD tabel users** |
| | `POST /api/admin/akun` | `{username, role, nomor_induk}` (NIM / NID / kode admin), password dibiarkan kosong |
| | `PUT /api/admin/akun/{id}` | `{username, reset_password}` ubah username / kosongkan password (**U** pada CRUD `users`) |
| | `DELETE /api/admin/akun/{id}` | |
| 11 Admin – Laporan BPP | `GET /api/admin/laporan-bpp?periode=&page=` | kartu per bulan + daftar ditunda/gagal |

`periode` boleh berisi id periode, `semua`, atau dikosongkan (= periode aktif).

## 6. Catatan keamanan (untuk bab keamanan laporan)

- Semua query memakai **prepared statement** (`?`), termasuk pencarian `LIKE` (karakter `%` `_` di-escape).
- Password disimpan sebagai **bcrypt**. Login gagal tidak membedakan "username salah" dan "password salah".
- Koneksi DB memakai user `siakad_app` dengan GRANT minimum (lihat `app_user.sql`), bukan root.
- Setiap perubahan data (KRS, persetujuan, pembayaran, akun, pengampu) dicatat ke `log_audit` dalam transaksi yang sama.
- Pesan error ke client dibuat umum; detail hanya ditulis di log server.
- Kuota kelas dijaga dengan `SELECT ... FOR UPDATE` + isolasi READ COMMITTED (sudah diuji 15–20 request bersamaan pada 1 kursi tersisa: hanya 1 yang berhasil).

## 7. Catatan untuk uji JMeter

Data generator membuat kelas yang hampir penuh. Sebelum uji beban "kirim KRS", tambah kuota dulu:

```sql
UPDATE dosen_pengampu_mk SET kuota = kuota + 20 WHERE id_periode = 15;
```

## 8. CRUD 2 tabel (syarat Tahap 3)

| Tabel | Create | Read | Update | Delete |
|---|---|---|---|---|
| `users` | Admin buat akun | Daftar akun | Admin edit username / kosongkan password | Admin hapus akun |
| `pembayaran_bpp` | Mahasiswa bayar BPP | Riwayat & daftar pembayaran | Admin ubah status | Mahasiswa batalkan pembayaran `ditunda` |

Semua perubahan tercatat di `log_audit`.
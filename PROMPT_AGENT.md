# PROMPT UNTUK AI AGENT – Perbaikan Proyek TUBES_SBD (Sistem Basis Data)

> Cara pakai: simpan file ini di root folder `TUBES_SBD/` dengan nama `PROMPT_AGENT.md`.
> Lalu di VS Code, ketik ke AI Agent: **"Baca PROMPT_AGENT.md. Kerjakan BAGIAN A (konteks & aturan) sebagai pegangan, lalu kerjakan FASE 1 saja. Berhenti dan beri ringkasan setelah fase selesai."**
> Setelah selesai dan sudah dicek, lanjutkan: "Kerjakan FASE 2", dan seterusnya.
> Kerjakan satu fase per sesi supaya mudah dicek dan bisa di-commit oleh anggota yang berbeda (Panduan mewajibkan commit dari semua anggota).

---

## BAGIAN A – KONTEKS PROYEK (WAJIB DIBACA DULU)

Kamu adalah asisten pengembang untuk proyek Tugas Besar mata kuliah Sistem Basis Data. Proyek ini adalah aplikasi web kampus (KRS, pembayaran BPP, dosen pengampu) di atas **MySQL 8.0 (InnoDB)**, database bernama `kampus_baru`.

### A.1 Struktur proyek saat ini
```
TUBES_SBD/
├── schema.sql              ← dump phpMyAdmin, 11 tabel
├── skrip_generator.py      ← Python + Faker, membuat 1 juta baris krs_mahasiswa
├── README.md               ← baru berisi nama anggota
├── backend/  (Go, net/http, go-sql-driver/mysql, bcrypt)
│   ├── main.go             ← login, set-password, admin buat user
│   ├── mahasiswa_crud.go   ← CRUD KRS & BPP milik mahasiswa
│   ├── dosen_crud.go       ← CRUD dosen_prodi & dosen_pengampu_mk, fungsi requireRole
│   ├── admin_crud.go       ← admin lihat/ubah status KRS & BPP
│   └── laporan_agregasi.go ← 3 laporan (mhs: BPP lunas, admin: BPP tertunggak, dosen: top-10 IPK)
└── frontend/ (HTML + CSS + JS vanilla)
    ├── login.html/.js
    ├── dashboard_mahasiswa.html/.js/.css
    ├── dashboard_dosen.html/.js/.css
    ├── dashboard_admin.html/.js/.css
    └── dashboard.html      ← FILE KOSONG
```

### A.2 Tabel database (sesuai ERD)
`fakultas`, `prodi`, `mahasiswa`, `dosen`, `admin`, `users` (username UNIQUE, password, role enum admin/dosen/mahasiswa, FK id_mahasiswa/id_dosen/id_admin), `matakuliah`, `dosen_prodi`, `dosen_pengampu_mk`, `pembayaran_bpp` (status enum ditunda/lunas/gagal), `krs_mahasiswa` (**tabel besar, 1.000.000 baris**, status enum menunggu/disetujui/ditolak).

### A.3 Konsep aplikasi (dari ide kelompok – JANGAN diubah tanpa alasan)
- **Login**: sistem mengenali role (mahasiswa / dosen / admin). Tidak ada registrasi bebas. User tanpa akun diarahkan untuk konsultasi ke admin.
- **Pembuatan akun**: admin membuat **username + role** (password masih kosong). User lalu membuat password sendiri.
- **Mahasiswa**: mengisi KRS (lihat daftar MK → pilih → submit → menunggu persetujuan admin), membayar BPP, melihat laporan BPP **lunas** saja + ringkasan total nominal & jumlah per bulan.
- **Dosen**: memilih prodi yang diajar, memilih MK yang diampu, melihat laporan **10 mahasiswa IPK tertinggi** di prodi yang dipilih (hanya nama, NIM, IPK).
- **Admin**: menyetujui/menolak KRS, mengubah status pembayaran BPP, membuat akun, melihat laporan BPP **ditunda & gagal** + ringkasan per bulan + paginasi.

### A.4 Ketentuan Panduan Tugas Besar yang harus dipenuhi
1. ERD + `schema.sql` lengkap dengan constraint: PK, FK, NOT NULL, UNIQUE, **CHECK**.
2. Satu tabel ≥ 1.000.000 baris dari skrip generator; FK valid; data bervariasi; catat waktu & ukuran tabel.
3. Aplikasi: login multi-role, CRUD ≥ 2 tabel, **pencarian + filter + paginasi pada tabel besar**, **satu fitur transaksi yang mengubah > 1 tabel**, satu halaman laporan/agregasi, diagram arsitektur, **README dengan satu perintah jalan (idealnya `docker-compose up`)**.
4. Stress test **Apache JMeter**: ≥ 4 skenario (login, pencarian tabel besar, laporan, tulis/transaksi), data uji dari CSV, assertion, token ditangani dengan Extractor, load test + stress test bertahap (10/25/50/100/200 thread), cek konsistensi data setelah beban.
5. Backup & recovery: `mysqldump --single-transaction --routines --triggers`, binary log ROW, simulasi bencana, PITR dengan `mysqlbinlog`, `CHECKSUM TABLE`, skrip backup terjadwal + rotasi.
6. Keamanan: RBAC MySQL (≥ 3 role, ≥ 10 GRANT termasuk level kolom & satu `WITH GRANT OPTION`, satu `REVOKE`), aplikasi **tidak boleh pakai root**, VIEW untuk sembunyikan kolom sensitif, **satu kolom terenkripsi**, password di-hash bcrypt, kunci di environment variable, demo SQL Injection (versi rentan vs prepared statement), validasi input, **tabel audit log** (siapa, kapan, apa).

### A.5 MASALAH yang ditemukan di kode saat ini (yang harus diperbaiki)
1. **Otorisasi bisa dipalsukan**: `requireRole` hanya membaca header `X-User-Role`, `X-Mahasiswa-ID`, `X-Dosen-ID` yang dikirim frontend. Siapa pun bisa mengirim header `X-User-Role: admin`.
2. **Endpoint `/api/auth/set-password` bisa mengganti password akun siapa pun** hanya dengan mengetahui username (pengambilalihan akun).
3. **Tidak ada fitur transaksi** yang mengubah lebih dari satu tabel dalam satu `BEGIN…COMMIT`.
4. **ID database tampil di halaman** ("ID Mahasiswa: 123", kolom "ID KRS", "ID Bayar", "ID MK", "ID Prodi", input "ID Mahasiswa/Dosen/Admin", username seed `mhs_123`).
5. `skrip_generator.py` memakai hash palsu (`$2b$12$testseed...`) sehingga **tidak ada akun seed yang bisa login** (penting untuk JMeter).
6. Backend default terhubung sebagai `root` dengan password kosong.
7. `schema.sql` belum ada CHECK, belum ada index untuk pencarian/filter di tabel besar, belum ada tabel audit, belum ada kolom terenkripsi, `users.password` NOT NULL (padahal konsepnya password kosong sampai user membuat sendiri).
8. Frontend memakai `innerHTML` dengan data dari database tanpa escape (rawan XSS).
9. Tidak ada docker-compose, diagram arsitektur, skrip backup, file JMeter, skrip keamanan SQL.
10. `API_BASE` di-hardcode `http://localhost:8080` di setiap file JS.

### A.6 ATURAN KERJA UNTUK AGENT
- Bahasa: komentar kode, pesan error ke user, dan dokumentasi dalam **Bahasa Indonesia**.
- **Semua query wajib prepared statement** (`?` placeholder). Satu-satunya pengecualian adalah endpoint demo SQL Injection yang sengaja rentan (Fase 6) dan harus dimatikan secara default.
- Jangan menghapus fitur yang sudah ada kecuali diminta di prompt ini. Jangan mengubah stack (tetap Go + HTML/JS vanilla + MySQL 8).
- **ATURAN ID**: kolom ID (id_mahasiswa, id_krs, id_bayar, id_dp, id_pengampu, id_prodi, id_matakuliah, id_user, id_admin, id_dosen, dll.) **tidak boleh pernah ditampilkan sebagai teks** di halaman website. Di setiap tabel, ganti kolom ID dengan kolom **"No"** berisi nomor urut yang memperhitungkan paginasi: `no = (page - 1) * limit + index + 1`. ID boleh tetap dipakai secara internal (atribut `data-id`, parameter tombol, request ke API), tetapi tidak terlihat. Identitas yang ditampilkan ke user: **nama, NIM, NID, kode_admin, nama prodi, nama mata kuliah**.
- Jangan pernah menulis password, secret JWT, atau kunci enkripsi di dalam kode. Gunakan environment variable + file `.env.example` (tanpa nilai asli). Tambahkan `.env` ke `.gitignore`.
- Setelah setiap fase: pastikan `go build ./...` dan `go vet ./...` lolos, lalu tulis ringkasan: file yang diubah, cara mengetes, dan hal yang perlu dicek manual. **Berhenti dan tunggu perintah berikutnya.**
- Jika ada keputusan yang tidak jelas, pilih opsi paling sederhana yang tetap memenuhi Panduan, dan tulis alasannya di ringkasan.

---

## FASE 1 – Database: schema.sql, migrasi, CHECK, index, tabel audit, kolom terenkripsi

Database `kampus_baru` sudah ada dan sudah berisi data. Jadi buat **dua** hal:

**1a. Perbarui `schema.sql`** menjadi skrip bersih (bukan dump phpMyAdmin) yang bisa dijalankan dari nol: `CREATE DATABASE IF NOT EXISTS kampus_baru`, lalu semua `CREATE TABLE` dengan PK, FK, NOT NULL, UNIQUE, CHECK, dan index ditulis langsung di dalam `CREATE TABLE` (tidak dipisah ALTER). Engine InnoDB, utf8mb4.

**1b. Buat `database/migrations/001_update_tubes.sql`** berisi `ALTER TABLE` untuk mengubah database yang sudah ada tanpa menghapus data. Urutkan dengan aman (bersihkan data yang melanggar dulu, baru tambah constraint).

Perubahan yang harus ada:
1. **CHECK constraint**:
   - `mahasiswa.ipk BETWEEN 0.00 AND 4.00`
   - `mahasiswa.tahun_masuk BETWEEN 2000 AND 2100`
   - `matakuliah.jumlah_sks BETWEEN 1 AND 6`
   - `krs_mahasiswa.tingkat_semester BETWEEN 1 AND 14`
   - `pembayaran_bpp.tingkat_semester BETWEEN 1 AND 14`
   - `pembayaran_bpp.total_harga > 0`
   - `users`: CHECK bahwa sesuai role hanya satu FK yang terisi, misalnya `(role='mahasiswa' AND id_mahasiswa IS NOT NULL AND id_dosen IS NULL AND id_admin IS NULL) OR (role='dosen' AND ...) OR (role='admin' AND ...)`.
2. **`users.password` diubah menjadi `VARCHAR(255) NULL`**. `NULL` artinya akun belum diaktivasi (user belum membuat password). Tambahkan kolom `users.created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP` dan `users.password_set_at DATETIME NULL`.
3. **Kuota mata kuliah** (dipakai untuk fitur transaksi di Fase 3): tambahkan ke `matakuliah`:
   - `kuota INT NOT NULL DEFAULT 40`
   - `terisi INT NOT NULL DEFAULT 0`
   - `CHECK (terisi >= 0 AND terisi <= kuota)`
   - Arti `terisi` = jumlah baris `krs_mahasiswa` untuk MK itu yang berstatus `'menunggu'` atau `'disetujui'`.
   - Di migrasi: hitung `terisi` dari data yang ada (`UPDATE matakuliah m JOIN (SELECT id_matakuliah, COUNT(*) c FROM krs_mahasiswa WHERE status_persetujuan IN ('menunggu','disetujui') GROUP BY id_matakuliah) x ...`), lalu set `kuota = terisi + (angka acak 10–60)` agar CHECK lolos. Baru tambahkan CHECK setelah itu.
4. **Kolom terenkripsi**: tambahkan `mahasiswa.no_hp VARBINARY(255) NULL` (isi berupa ciphertext AES-256-GCM yang dienkripsi di backend Go; kuncinya dari env `APP_ENC_KEY`). Jelaskan di komentar SQL bahwa kolom ini terenkripsi.
5. **Cegah KRS ganda**: `UNIQUE KEY uq_krs (id_mahasiswa, id_matakuliah, tingkat_semester)`. Di migrasi, sebelum menambahkan UNIQUE, hapus duplikat yang sudah ada (pertahankan `id_krs` terkecil) lalu hitung ulang `matakuliah.terisi`.
6. **Index untuk pencarian/filter di tabel besar** (sesuaikan dengan query di backend):
   - `krs_mahasiswa (status_persetujuan, id_krs)`
   - `krs_mahasiswa (id_mahasiswa, tingkat_semester)`
   - `krs_mahasiswa (tingkat_semester, status_persetujuan)`
   - `pembayaran_bpp (status_pembayaran, tanggal_bayar)`
   - `pembayaran_bpp (id_mahasiswa, status_pembayaran, tanggal_bayar)`
   - `mahasiswa (id_prodi, ipk)` untuk laporan top-10 IPK
   - `mahasiswa (nama_lengkap)`
7. **Tabel audit**:
   ```
   audit_log (
     id_log BIGINT PK AUTO_INCREMENT,
     waktu DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
     pelaku VARCHAR(60) NOT NULL,        -- username aplikasi, atau CURRENT_USER() bila dari luar aplikasi
     tabel VARCHAR(60) NOT NULL,
     aksi ENUM('INSERT','UPDATE','DELETE') NOT NULL,
     id_baris BIGINT NOT NULL,
     data_lama JSON NULL,
     data_baru JSON NULL,
     INDEX (tabel, waktu)
   )
   ```
   Buat **trigger** `AFTER UPDATE` pada `krs_mahasiswa` (bila status_persetujuan berubah), `AFTER UPDATE` pada `pembayaran_bpp` (bila status_pembayaran berubah), `AFTER DELETE` pada `krs_mahasiswa`, dan `AFTER INSERT/UPDATE/DELETE` pada `users` (**jangan** simpan isi kolom password di JSON, cukup tulis `"password_diubah": true`). Kolom `pelaku` diisi `COALESCE(@app_user, CURRENT_USER())` – backend akan men-set `SET @app_user = ?` di dalam transaksi yang sama sebelum melakukan UPDATE/DELETE.
8. Simpan trigger di file terpisah `database/triggers.sql` juga (pakai `DELIMITER`), dan sertakan di `schema.sql`.

Tambahkan juga file `database/README.md` yang menjelaskan urutan menjalankan: `schema.sql` (database baru) **atau** `migrations/001_update_tubes.sql` (database lama), lalu `triggers.sql`.

Di ringkasan, **sebutkan perubahan yang harus digambar ulang di ERD** (kolom baru `kuota`, `terisi`, `no_hp`, `created_at`, `password_set_at`, tabel baru `audit_log`).

---

## FASE 2 – Skrip generator data

Perbarui `skrip_generator.py`:
1. Koneksi database dibaca dari environment variable (`DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASS`, `DB_NAME`), dengan `python-dotenv` opsional. Jangan hardcode password.
2. Tambahkan opsi `--reset` yang mengosongkan tabel dengan urutan aman (`SET FOREIGN_KEY_CHECKS=0; TRUNCATE ...; SET FOREIGN_KEY_CHECKS=1`) sebelum generate ulang.
3. **Username seed tidak boleh mengandung ID database**. Gunakan: mahasiswa → `nim`, dosen → `nid`, admin → `kode_admin`.
4. **Password seed memakai bcrypt asli**: hitung SATU KALI `bcrypt.hashpw(b"Kampus123!", bcrypt.gensalt(rounds=10))` lalu pakai hash yang sama untuk semua akun seed (supaya cepat). Sisakan sekitar 3% akun mahasiswa dengan `password = NULL` (akun belum aktivasi) untuk demo fitur aktivasi. Tulis password seed ini di README bagian "Akun uji" dan beri catatan bahwa ini data fiktif.
5. `matakuliah`: isi `kuota` dan `terisi`. Setelah `krs_mahasiswa` selesai dibuat, hitung ulang `terisi` dengan satu `UPDATE ... JOIN (SELECT ... GROUP BY)` lalu set `kuota = GREATEST(kuota, terisi + acak 10–60)`.
6. `krs_mahasiswa`: hindari duplikat `(id_mahasiswa, id_matakuliah, tingkat_semester)` (pakai `set` di Python; kalau terlalu berat memori, gunakan `INSERT IGNORE` lalu ulangi sampai total tepat 1.000.000). Total akhir **harus tepat 1.000.000**.
7. `mahasiswa.no_hp`: isi dengan nomor HP fiktif (`08xx...`) yang **dienkripsi AES-256-GCM** memakai kunci dari env `APP_ENC_KEY` (base64 32 byte), format yang sama persis dengan yang akan dipakai backend Go: `nonce(12 byte) || ciphertext+tag`. Pakai library `cryptography` (AESGCM). Buat fungsi kecil yang bisa dipakai ulang.
8. Setelah selesai, cetak: `SELECT COUNT(*)` tiap tabel (termasuk audit_log), ukuran tabel dari `information_schema.TABLES` (data_length & index_length), waktu proses per tabel dan total (fitur ini sudah ada, pertahankan).
9. **Ekspor file CSV untuk JMeter** ke folder `jmeter/data/`:
   - `users_mahasiswa.csv` (username,password) – 2.000 akun mahasiswa aktif acak
   - `users_admin.csv` – 200 akun admin
   - `users_dosen.csv` – 300 akun dosen
   - `keyword_nim.csv` – 2.000 prefix NIM / potongan nama dari data mahasiswa yang benar-benar ada
   - `matakuliah_tersedia.csv` – daftar id_matakuliah yang masih punya sisa kuota (untuk skenario tulis)
10. Buat `requirements.txt` (`faker`, `mysql-connector-python`, `bcrypt`, `cryptography`, `python-dotenv`).

Pastikan tidak ada baris yatim (FK tetap valid) dan distribusi tetap tidak seragam seperti sekarang.

---

## FASE 3 – Backend Go: autentikasi aman, otorisasi dari token, fitur transaksi

### 3.1 Konfigurasi
- Baca semua konfigurasi dari env: `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASS`, `DB_NAME`, `PORT`, `JWT_SECRET`, `APP_ENC_KEY`, `DB_MAX_OPEN_CONNS` (default 25), `DB_MAX_IDLE_CONNS` (default 10), `ENABLE_VULN_DEMO` (default `false`).
- **Hapus default `root`**. Jika `DB_USER` kosong atau bernilai `root`, tampilkan peringatan jelas di log (lebih baik: hentikan aplikasi dengan pesan "aplikasi tidak boleh terhubung sebagai root, gunakan akun app_kampus").
- Jika `JWT_SECRET` atau `APP_ENC_KEY` kosong → aplikasi berhenti dengan pesan error.
- Buat `backend/.env.example`. Jalankan `go mod tidy` (dependensi di go.mod saat ini salah ditandai `// indirect`).
- Rapikan struktur: pindahkan helper (writeJSON, parsePagination, requireRole, middleware) ke file `helpers.go` / `auth.go`. Boleh tetap satu package `main`.

### 3.2 Autentikasi berbasis token (ganti header yang bisa dipalsukan)
- Login (`POST /api/auth/login`) mengembalikan **JWT** (HS256, library `github.com/golang-jwt/jwt/v5`, masa berlaku 8 jam) berisi `sub` (id_user), `username`, `role`, `ref_id` (id_mahasiswa / id_dosen / id_admin sesuai role).
- Jika `users.password IS NULL` → balas 403 dengan pesan "Akun belum diaktivasi. Silakan aktivasi akun terlebih dahulu."
- Pesan gagal login tetap umum ("username atau password salah") untuk mencegah enumerasi username.
- Buat middleware `authRequired(roles ...string)` yang membaca header `Authorization: Bearer <token>`, memverifikasi tanda tangan & masa berlaku, lalu menaruh klaim di `context`. **Hapus total** pemakaian `X-User-Role`, `X-Mahasiswa-ID`, `X-Dosen-ID`, `X-User-ID`, dan update header CORS.
- **ID mahasiswa / dosen selalu diambil dari token, bukan dari URL, query, atau body.** Ubah route:
  - `GET /api/mahasiswa/{id_mahasiswa}/krs` → `GET /api/mahasiswa/krs`
  - `GET /api/mahasiswa/{id_mahasiswa}/bpp` → `GET /api/mahasiswa/bpp`
  - `GET /api/mahasiswa/{id_mahasiswa}/laporan/bpp-lunas` → `GET /api/mahasiswa/laporan/bpp-lunas`
  - `GET /api/dosen/{id_dosen}/prodi` → `GET /api/dosen/prodi`
  - `GET /api/dosen/{id_dosen}/matakuliah` → `GET /api/dosen/matakuliah`
  - Field `id_mahasiswa` / `id_dosen` di body request dihapus/diabaikan.
  - `UPDATE`/`DELETE` milik mahasiswa/dosen selalu memakai `WHERE ... AND id_mahasiswa = <dari token>`.
- Tambahkan `GET /api/me` → mengembalikan profil untuk header dashboard tanpa ID: mahasiswa (nama_lengkap, nim, nama_prodi, tahun_masuk, semester berjalan dihitung dari tahun_masuk, no_hp yang sudah didekripsi), dosen (nama_lengkap, nid, kode_dosen), admin (nama_lengkap, kode_admin).

### 3.3 Aktivasi akun (perbaikan celah set-password)
- Ganti `POST /api/auth/set-password` menjadi `POST /api/auth/aktivasi` dengan body `{ username, nomor_induk, tanggal_lahir, password, konfirmasi_password }`.
  - `nomor_induk` = NIM (mahasiswa) / NID (dosen) / kode_admin (admin) yang terhubung dengan username itu, dan `tanggal_lahir` harus cocok dengan data di tabel entitasnya. Ini bukti bahwa yang mengaktivasi adalah pemilik akun.
  - Hanya berhasil jika `password IS NULL` (`UPDATE users SET password=?, password_set_at=NOW() WHERE id_user=? AND password IS NULL`). Jika sudah aktif → "Akun sudah aktif. Jika lupa password, hubungi admin untuk reset."
  - Validasi password: minimal 8 karakter, ada huruf dan angka; `password == konfirmasi_password`.
  - Hash dengan bcrypt (cost 10).
  - Pesan error dibuat umum ("data verifikasi tidak cocok") agar tidak membocorkan data mana yang salah.
- Tambahkan `PATCH /api/auth/ganti-password` (user yang sudah login, wajib password lama).

### 3.4 Admin – kelola akun tanpa memakai ID
- `GET /api/admin/entitas-tanpa-akun?role=mahasiswa&q=...&page=` → daftar mahasiswa/dosen/admin yang **belum punya baris di users** (pakai `LEFT JOIN users ... WHERE u.id_user IS NULL`), dengan pencarian berdasarkan NIM/NID/kode/nama, terpaginasi. Kembalikan `nomor_induk` dan `nama_lengkap` (ID internal boleh ikut dikirim sebagai `ref` untuk dipakai tombol, tapi tidak ditampilkan).
- `POST /api/admin/users` body `{ role, nomor_induk, username }` → backend mencari id entitas dari NIM/NID/kode_admin, lalu `INSERT INTO users (username, password, role, id_...) VALUES (?, NULL, ?, ?)`. Jika `username` kosong, default = nomor_induk.
- `GET /api/admin/users?role=&status=aktif|belum_aktif&q=&page=` → daftar akun (username, role, nama pemilik, nomor induk, status aktif/belum, tanggal dibuat). Paginasi.
- `PATCH /api/admin/users/{id}/reset-password` → set `password = NULL` (user harus aktivasi ulang). Admin tidak boleh me-reset dirinya sendiri lewat endpoint ini.
- `DELETE /api/admin/users/{id}` → hapus akun (admin tidak boleh menghapus akunnya sendiri).
- Semua aksi admin yang mengubah data dijalankan dalam transaksi yang diawali `SET @app_user = ?` (username admin dari token) supaya trigger audit mencatat pelaku.

### 3.5 FITUR TRANSAKSI (wajib Panduan: mengubah > 1 tabel) – "Submit KRS"
Ganti alur KRS lama (tambah MK satu per satu, satu INSERT per klik) dengan alur keranjang:

`POST /api/mahasiswa/krs/submit` body `{ tingkat_semester, id_matakuliah: [ ... ] }`

Langkah di backend dalam **satu transaksi** (`db.BeginTx` dengan isolation `READ COMMITTED` atau default `REPEATABLE READ`):
1. Validasi: 1–10 MK, tidak ada ID ganda, `tingkat_semester` 1–14.
2. `SET @app_user = ?` (username dari token).
3. **Kunci baris MK** dengan urutan id naik (mencegah deadlock): `SELECT id_matakuliah, nama_matakuliah, jumlah_sks, kuota, terisi FROM matakuliah WHERE id_matakuliah IN (...) ORDER BY id_matakuliah FOR UPDATE`.
4. Cek semua MK ada; cek tiap MK `terisi < kuota`; cek MK belum pernah diambil mahasiswa ini di semester yang sama dengan status menunggu/disetujui.
5. Cek total SKS: SKS yang sudah diambil semester ini (status menunggu/disetujui) + SKS baru ≤ **24**.
6. `INSERT INTO krs_mahasiswa (...) VALUES (...),(...)` (multi-row, status `'menunggu'`).
7. `UPDATE matakuliah SET terisi = terisi + 1 WHERE id_matakuliah IN (...)`.
8. `INSERT INTO audit_log` satu baris ringkasan `aksi='INSERT', tabel='krs_mahasiswa'` berisi daftar MK (JSON).
9. `COMMIT`. Jika ada langkah gagal → `ROLLBACK` dan kembalikan pesan yang jelas (mis. "Kuota mata kuliah Basis Data (MK0003) sudah penuh", "Total SKS melebihi 24").
10. Tangani error deadlock MySQL (1213) dan lock wait timeout (1205) dengan retry maksimal 3 kali.

Jaga konsistensi `terisi` di endpoint lain (semuanya juga dalam transaksi + `SELECT ... FOR UPDATE` pada baris KRS):
- Mahasiswa membatalkan KRS (`DELETE /api/mahasiswa/krs/{id_krs}`, hanya status `'menunggu'`) → hapus baris + `terisi - 1`.
- Admin mengubah status KRS: `menunggu/disetujui → ditolak` → `terisi - 1`; `ditolak → menunggu/disetujui` → cek kuota lalu `terisi + 1`; `menunggu ↔ disetujui` → `terisi` tidak berubah.
- Admin menghapus KRS → jika statusnya menunggu/disetujui, `terisi - 1`.
- Hapus endpoint `PUT /api/mahasiswa/krs/{id_krs}` (mengganti MK) **atau** ubah menjadi transaksi yang mengurangi `terisi` MK lama dan menambah MK baru. Pilih yang lebih sederhana dan tulis alasannya.

Tambahkan juga `GET /api/mahasiswa/matakuliah` yang menampilkan `kuota`, `terisi`, `sisa_kuota`, dan menandai MK yang sudah diambil mahasiswa di semester terpilih.

### 3.6 Pembayaran BPP (mahasiswa)
- Validasi `tingkat_semester` 1–14 dan `total_harga` dalam rentang wajar (mis. 1.000.000 – 15.000.000).
- Tolak jika sudah ada pembayaran `'lunas'` atau `'ditunda'` untuk semester yang sama (cek di dalam transaksi dengan `FOR UPDATE`).

### 3.7 Pencarian & filter pada tabel besar (KRS, untuk admin)
Endpoint `GET /api/admin/krs` sudah ada, perbaiki:
- Filter: `status`, `tingkat_semester`, `nim` (**ganti filter `id_mahasiswa` menjadi `nim`**), `prodi` (nama/id prodi dari dropdown), `q` (nama mahasiswa atau nama mata kuliah), rentang `tanggal_dari`/`tanggal_sampai`.
- Pencarian NIM memakai **prefix** `LIKE 'xxx%'` (bisa memakai index), bukan `'%xxx%'`.
- `limit` maksimal 100. Jangan pernah memuat semua baris.
- `COUNT(*)` di atas 1 juta baris yang di-JOIN itu berat. Jika tidak ada filter teks, hitung dari `krs_mahasiswa` saja tanpa JOIN. Tambahkan juga field `has_next` (ambil `limit+1` baris).
- Respons tidak perlu mengembalikan `id_mahasiswa`/`id_matakuliah`; cukup `id_krs` (untuk aksi tombol), nim, nama, nama MK, SKS, semester, status, tanggal.
- Jalankan `EXPLAIN` untuk query utama dan simpan hasilnya di `docs/explain_query.md` (sebagai bukti index terpakai).

### 3.8 Dosen
- `POST /api/dosen/prodi` body `{ id_prodi }` (dari dropdown nama prodi). `POST /api/dosen/matakuliah` body `{ id_matakuliah }` (dari hasil pencarian nama MK, karena ada 3.000 MK – jangan dropdown 3.000 item).
- Tambahkan `GET /api/matakuliah/cari?q=&page=` (untuk dosen & mahasiswa) terpaginasi.
- Laporan top-10 IPK: pertahankan (hanya nama_lengkap, nim, ipk). Respons tidak perlu mengembalikan `id_prodi`, kembalikan `nama_prodi`.

### 3.9 Umum
- Backend **juga menyajikan folder frontend** sebagai file statis (`http.FileServer`) di `/`, sehingga frontend dan API berada di origin yang sama dan CORS `*` bisa dihapus/dipersempit.
- Validasi input di semua endpoint (tipe, panjang string maks, enum, rentang angka). Batasi ukuran body (`http.MaxBytesReader`, mis. 1 MB).
- Jangan kirim pesan error SQL mentah ke client; log di server saja.
- Tambahkan `GET /api/health` yang juga mengecek `db.PingContext`.
- Tambahkan timeout server (`ReadTimeout`, `WriteTimeout`) dan context timeout untuk query.

---

## FASE 4 – Frontend: hilangkan ID, nomor urut, alur baru

### 4.1 Umum
- Buat `frontend/js/api.js` berisi: `API_BASE = ""` (same origin), fungsi `apiFetch(path, options)` yang otomatis menambahkan `Authorization: Bearer <token>`, menangani 401 (hapus sesi, arahkan ke login), dan parsing JSON. Semua file JS memakai fungsi ini.
- Simpan token di `sessionStorage` (bukan localStorage) dengan key `kampus_token`; data profil dari `GET /api/me`.
- Buat fungsi `escapeHtml()` dan gunakan setiap kali menampilkan data dari server lewat `innerHTML` (atau gunakan `textContent`).
- Buat fungsi `renderPagination()` yang dipakai ulang: tombol Sebelumnya / Berikutnya, info "Halaman X dari Y (total Z data)".
- Format rupiah `Rp 2.500.000`, format tanggal Indonesia (`16 Des 2026, 14:30`), status sebagai badge berwarna.
- Hapus file `dashboard.html` yang kosong.
- Header dashboard: **"Halo, {nama_lengkap} ({NIM/NID/kode}) – {role}"**. Hapus semua teks "ID Mahasiswa: ..." / "ID Dosen: ...".

### 4.2 ATURAN ID DI SEMUA TABEL
Di setiap tabel, kolom pertama adalah **"No"** = `(page - 1) * limit + index + 1`. Hapus header dan sel: "ID KRS", "ID Bayar", "ID", "ID MK", "ID Prodi". ID tetap disimpan di `data-id` atau dipakai di `onclick` / event listener untuk aksi tombol.

### 4.3 Login (`login.html`)
- Tab "Masuk" dan tab "Aktivasi Akun" (ganti "Atur Password").
- Form aktivasi: Username (dari admin), NIM/NID/Kode Admin, Tanggal Lahir, Password Baru, Konfirmasi Password, dengan validasi di sisi client juga.
- Jika login dibalas "akun belum diaktivasi", otomatis pindah ke tab Aktivasi dengan username terisi.
- Pertahankan kotak "Belum punya akun? Hubungi admin".

### 4.4 Dashboard Mahasiswa
- **Halaman Isi KRS (alur keranjang)**:
  1. Pilih tingkat semester (default = semester berjalan dari `/api/me`).
  2. Tabel daftar MK tersedia (No, Nama MK, SKS, Sisa Kuota, tombol "+ Tambah") dengan kolom pencarian nama MK dan paginasi. MK yang penuh atau sudah diambil: tombol nonaktif.
  3. Panel "Keranjang KRS" menampilkan MK terpilih, total SKS berjalan (peringatan bila > 24), tombol hapus per item.
  4. Tombol "Submit KRS" → konfirmasi → `POST /api/mahasiswa/krs/submit`. Tampilkan pesan sukses/gagal dari server.
  - Hapus input "ID Mata Kuliah" manual.
- **Riwayat KRS**: tabel (No, Mata Kuliah, SKS, Semester, Status, Tanggal Submit, Aksi "Batalkan" hanya bila status menunggu), filter semester & status, paginasi.
- **Pembayaran BPP**: form (semester, nominal) + riwayat pembayaran (No, Semester, Nominal, Status, Tanggal).
- **Laporan BPP Lunas**: kartu ringkasan (total nominal, jumlah transaksi), tabel ringkasan per bulan (No, Bulan "Januari 2026", Jumlah, Total), tabel rincian (No, Semester, Nominal, Tanggal), filter bulan, paginasi. Hanya data `lunas`.

### 4.5 Dashboard Dosen
- **Prodi yang Diajar**: dropdown nama prodi (+ fakultas) dan tombol Tambah; tabel (No, Nama Prodi, Fakultas, Aksi Ubah/Hapus). Ubah = pilih prodi lain dari dropdown. Hapus input "ID Prodi".
- **Mata Kuliah yang Diampu**: kotak pencarian nama MK → hasil terpaginasi dengan tombol "Ampu"; tabel MK yang diampu (No, Nama MK, SKS, Aksi Hapus). Hapus input "ID Mata Kuliah".
- **Laporan Top 10 IPK**: dropdown prodi → tabel (Peringkat 1–10, Nama Lengkap, NIM, IPK). Hanya tiga kolom data itu.

### 4.6 Dashboard Admin
- **Kelola Akun**:
  - Form Buat Akun: pilih role → kotak cari NIM/NID/Kode Admin atau nama (memanggil `entitas-tanpa-akun`) → pilih dari hasil → muncul konfirmasi nama pemilik → isi username (default = nomor induk) → Simpan. Setelah berhasil tampilkan pesan: "Akun dibuat. Berikan username **xxx** kepada pemilik untuk aktivasi."
  - Hapus input "ID Mahasiswa / Dosen / Admin".
  - Tabel daftar akun (No, Username, Role, Nama, Nomor Induk, Status Aktif/Belum Aktif, Aksi Reset Password / Hapus) dengan filter & paginasi.
- **Persetujuan KRS** (tabel besar 1 juta baris): filter status, semester, prodi, NIM (prefix), kata kunci nama/MK, rentang tanggal; tabel (No, NIM, Nama, Mata Kuliah, SKS, Semester, Status, Tanggal, Ubah Status). Ganti "Filter ID Mahasiswa" menjadi "Filter NIM". Tambahkan checkbox + tombol "Setujui yang dipilih" (opsional, satu transaksi).
- **Status Pembayaran BPP**: filter status, semester, NIM; tabel (No, NIM, Nama, Semester, Nominal, Status, Tanggal, Ubah Status).
- **Laporan BPP Tertunggak**: kartu ringkasan, tabel ringkasan per bulan, rincian (No, NIM, Nama, Semester, Nominal, Status, Tanggal), filter status (ditunda/gagal) & bulan, paginasi.

Setelah fase ini, cari ulang di seluruh folder `frontend/` kata `id_`, `ID `, `#${` untuk memastikan tidak ada ID yang tampil sebagai teks.

---

## FASE 5 – Docker, README, diagram arsitektur

1. `backend/Dockerfile` (multi-stage, image akhir kecil, menyalin folder frontend).
2. `docker-compose.yml` di root:
   - `mysql` (image `mysql:8.0`), volume data, port 3306, `command` mengaktifkan binary log: `--log-bin=mysql-bin --binlog-format=ROW --server-id=1 --slow-query-log=1 --long-query-time=1`.
   - Folder `database/` dipasang ke `/docker-entrypoint-initdb.d` dengan urutan: `01_schema.sql`, `02_triggers.sql`, `03_security.sql` (Fase 6).
   - `backend` (depends_on mysql dengan healthcheck), env dari `.env`, port 8080.
   - Service opsional `generator` (profile `seed`) untuk menjalankan `skrip_generator.py`.
3. `.env.example` di root, `.gitignore` (`.env`, `backups/`, `jmeter/results/`, `*.jtl`, dump besar).
4. `README.md` lengkap: anggota kelompok (pertahankan nama yang ada), deskripsi kasus (siapa pengguna, informasi apa yang paling sering dibutuhkan), fitur per role, cara menjalankan dengan **`docker compose up -d`** lalu `docker compose --profile seed run generator`, cara menjalankan tanpa Docker (Laragon/XAMPP), akun uji, daftar endpoint API, struktur folder, link ke dokumen di `docs/`.
5. `docs/arsitektur.md` berisi diagram **Mermaid**: Browser (frontend statis) → Backend Go (REST + JWT, pool koneksi) → MySQL 8 (InnoDB, binlog) → tempat backup (folder lokal `backups/` + salinan ke drive eksternal/cloud untuk aturan 3-2-1), plus JMeter sebagai penguji ke backend.

---

## FASE 6 – Keamanan (Tahap 6 Panduan)

1. **`database/security.sql`**:
   - Buat role: `role_admin_kampus`, `role_dosen`, `role_mahasiswa`, `role_app` (untuk backend), `role_auditor` (opsional).
   - Minimal **10 GRANT** yang bervariasi, contoh:
     - `role_admin_kampus`: SELECT, INSERT, UPDATE, DELETE pada `krs_mahasiswa`, `pembayaran_bpp`, `users`; `SELECT ON kampus_baru.* `.
     - `role_dosen`: SELECT, INSERT, DELETE pada `dosen_prodi` & `dosen_pengampu_mk`; SELECT pada `v_top_ipk`.
     - `role_mahasiswa`: SELECT pada `matakuliah`; INSERT pada `krs_mahasiswa`.
     - **Level kolom**: `GRANT SELECT (nim, nama_lengkap, ipk, id_prodi) ON mahasiswa TO role_dosen`; `GRANT UPDATE (status_persetujuan) ON krs_mahasiswa TO role_admin_kampus`; `GRANT UPDATE (status_pembayaran) ON pembayaran_bpp TO role_admin_kampus`.
     - `role_auditor`: SELECT pada `audit_log` saja.
     - Satu **`WITH GRANT OPTION`** (mis. user `kepala_admin` boleh meneruskan `SELECT ON kampus_baru.v_laporan_bpp_bulanan`).
   - Buat user MySQL dan berikan role (`GRANT role TO user` + `SET DEFAULT ROLE`): `app_kampus`, `admin_db1`, `dosen_db1`, `mhs_db1`, `kepala_admin`, `auditor1`. Password user diberi placeholder `'GANTI_PASSWORD'` dengan komentar agar diganti.
   - **`app_kampus` (least privilege)**: hanya SELECT/INSERT/UPDATE/DELETE pada tabel yang benar-benar dipakai backend, INSERT pada `audit_log`, tanpa DROP/ALTER/CREATE/GRANT. Backend wajib memakai user ini.
   - **VIEW**: `v_mahasiswa_publik` (tanpa email, tanggal_lahir, no_hp), `v_top_ipk` (nama, nim, ipk, nama_prodi), `v_laporan_bpp_bulanan` (ringkasan per bulan & status), `v_users_tanpa_password` (tanpa kolom password).
   - Satu skenario **REVOKE** beserta query pembuktiannya.
2. **`docs/keamanan/uji_rbac.sql`**: untuk setiap hak, satu query yang **berhasil** dan satu yang **ditolak** (tulis pesan error MySQL yang diharapkan, mis. `ERROR 1142 (42000): SELECT command denied...`, `ERROR 1143` untuk kolom). Tambahkan `docs/keamanan/subject_access_object.md` berisi tabel subject–access–object.
3. **`docs/keamanan/analisis_cia.md`**: minimal 3 ancaman (Confidentiality: kebocoran data mahasiswa/no HP; Integrity: mahasiswa mengubah status KRS/BPP sendiri lewat header palsu, SQL injection; Availability: query berat di 1 juta baris / banjir request) beserta mitigasi yang sudah diterapkan.
4. **Enkripsi**: `backend/crypto.go` berisi `Encrypt`/`Decrypt` AES-256-GCM dengan kunci dari `APP_ENC_KEY`. Dipakai untuk `mahasiswa.no_hp`. Tambahkan endpoint mahasiswa `PATCH /api/mahasiswa/no-hp` (validasi format nomor HP Indonesia) dan tampilkan nomor HP (sudah didekripsi) di profil mahasiswa. Buktikan di database bahwa isinya tidak terbaca (`SELECT HEX(no_hp) ...`).
5. **Demo SQL Injection**: buat `backend/demo_sqli.go` yang **hanya didaftarkan jika `ENABLE_VULN_DEMO=true`**:
   - `POST /api/demo/vuln/cari-mahasiswa` → query dirangkai dengan string (`"... WHERE nim = '" + input + "'"`) – contoh payload `' OR '1'='1` membocorkan semua data, atau `' UNION SELECT username, password, role FROM users -- `.
   - `POST /api/demo/aman/cari-mahasiswa` → query yang sama dengan prepared statement + validasi (NIM hanya angka, panjang maks).
   - Tulis `docs/keamanan/sql_injection.md`: kode sebelum/sesudah, payload, hasil, dan cara mengulanginya dengan curl.
   - Log peringatan besar saat demo aktif.
6. **Audit**: pastikan semua UPDATE/DELETE penting dari backend dilakukan dalam transaksi yang diawali `SET @app_user = ?` sehingga `audit_log.pelaku` berisi username aplikasi. Tambahkan halaman/endpoint admin `GET /api/admin/audit?page=` (tabel: No, Waktu, Pelaku, Tabel, Aksi, Ringkasan perubahan – tanpa ID baris) – opsional tapi disarankan.

---

## FASE 7 – Apache JMeter (Tahap 4 Panduan)

Buat folder `jmeter/`:
1. `jmeter/rencana_uji.jmx` (JMeter 5.6) dengan:
   - User Defined Variables: `HOST`, `PORT`, `THREADS`, `RAMPUP`, `DURATION` dibaca dari properti (`${__P(threads,10)}` dst.) agar bisa diatur dari command line.
   - HTTP Request Defaults, HTTP Header Manager (`Content-Type: application/json`, `Authorization: Bearer ${token}`).
   - **CSV Data Set Config** memakai file dari `jmeter/data/` (Fase 2).
   - Login → **JSON Extractor** mengambil `$.token` ke variabel `token`.
   - 4 Transaction Controller / Thread Group:
     1. **Login** (mahasiswa/admin/dosen dari CSV).
     2. **Pencarian tabel besar**: admin `GET /api/admin/krs?nim=${nim_prefix}&status=...&page=${__Random(1,20)}&limit=20`.
     3. **Laporan**: `GET /api/admin/laporan/bpp-tertunggak`, `GET /api/dosen/laporan/top10-ipk?id_prodi=${__Random(1,10)}`, `GET /api/mahasiswa/laporan/bpp-lunas`.
     4. **Tulis (transaksi)**: mahasiswa `POST /api/mahasiswa/krs/submit` dengan 1–3 MK dari CSV, lalu (opsional) membatalkan lagi agar data tidak terus bertambah.
   - Komposisi beban dengan Throughput Controller, contoh **60% pencarian, 20% laporan, 10% tulis, 10% login** (tulis alasannya di dokumen).
   - **Uniform/Gaussian Random Timer** sebagai think time (mis. 1–3 detik).
   - **Response Assertion** (kode 200/201) + **JSON Assertion** (field `data`/`message` ada) di setiap request. Untuk skenario tulis, respons 409 "kuota penuh" boleh dihitung sebagai respons bisnis yang valid – jelaskan keputusanmu.
   - Listener hanya untuk debugging (dinonaktifkan saat non-GUI).
2. `jmeter/run_load.sh` dan `jmeter/run_load.bat`: load test (mis. 20 thread, 5 menit) dalam mode non-GUI: `jmeter -n -t rencana_uji.jmx -Jthreads=20 -l results/load.jtl -e -o results/load_report`.
3. `jmeter/run_stress.sh` dan `.bat`: stress test bertahap **10, 25, 50, 100, 200 thread, tiap tahap 2 menit**, hasil tiap tahap di folder sendiri.
4. `jmeter/mysql_monitor.sql`: query yang dijalankan sebelum/sesudah uji: `SHOW GLOBAL STATUS LIKE 'Threads_connected'`, `'Max_used_connections'`, `'Innodb_row_lock_waits'`, `'Innodb_row_lock_time'`, `SHOW VARIABLES LIKE 'slow_query_log%'`, dan cara membaca slow query log.
5. `jmeter/cek_konsistensi.sql`: bukti data tetap benar setelah beban:
   - Tidak ada MK dengan `terisi > kuota` atau `terisi < 0`.
   - Untuk setiap MK, `terisi` = `COUNT(*)` KRS berstatus menunggu/disetujui (query selisih harus mengembalikan 0 baris).
   - Tidak ada duplikat `(id_mahasiswa, id_matakuliah, tingkat_semester)`.
   - Tidak ada mahasiswa dengan total SKS > 24 per semester dari KRS yang dibuat selama uji.
   - Jumlah baris KRS baru = jumlah sampel submit sukses di JMeter.
6. `jmeter/README.md`: spesifikasi lingkungan yang harus dicatat (CPU, RAM, disk, versi MySQL, versi JMeter, `DB_MAX_OPEN_CONNS`), kriteria lulus usulan (p95 < 2 detik, error < 1%), template tabel hasil per tahap (thread, throughput, avg, median, p95, p99, error %), dan panduan analisis bottleneck (backend CPU karena bcrypt di login, pool koneksi habis, lock pada baris `matakuliah` populer, query COUNT di tabel besar).

---

## FASE 8 – Backup & Recovery (Tahap 5 Panduan)

Buat folder `backup/`:
1. `backup/my.cnf.contoh` / penjelasan untuk Laragon (`my.ini`): `log_bin = mysql-bin`, `binlog_format = ROW`, `server_id = 1`, `binlog_expire_logs_seconds = 604800`.
2. `backup/backup_full.sh` dan `backup/backup_full.ps1` (Windows): `mysqldump --single-transaction --routines --triggers --events --source-data=2 --flush-logs kampus_baru | gzip > backups/full_YYYYmmdd_HHMM.sql.gz`, mencatat ukuran file dan lama proses ke `backups/backup.log`, **rotasi**: hapus full backup lebih dari 7 hari / sisakan 7 file terakhir. Kredensial dibaca dari file `--defaults-extra-file` atau env, bukan ditulis di skrip. Gunakan user khusus backup (buat di `security.sql`: `backup_user` dengan SELECT, LOCK TABLES, SHOW VIEW, TRIGGER, EVENT, RELOAD, REPLICATION CLIENT).
3. `backup/backup_binlog.sh` / `.ps1`: `FLUSH BINARY LOGS` lalu menyalin file binlog yang sudah tertutup ke `backups/binlog/` (backup incremental).
4. `backup/jadwal.md`: tabel jadwal satu minggu sesuai aturan **3-2-1** (hari/jam, jenis full/incremental, hot/cold, lokasi: disk lokal, drive eksternal, cloud), penentuan **RPO** (mis. 1 jam) dan **RTO** (mis. 30 menit) beserta alasannya, contoh entri `crontab` dan perintah `schtasks` Windows.
5. `backup/recovery_runbook.md`: langkah demi langkah:
   1. Catat `SELECT COUNT(*)` dan `CHECKSUM TABLE krs_mahasiswa, pembayaran_bpp, users, matakuliah` sebelum bencana.
   2. Full backup.
   3. Tambah data baru (mis. submit beberapa KRS lewat aplikasi), catat waktunya.
   4. Simulasi bencana: `DELETE FROM pembayaran_bpp;` atau `DROP TABLE krs_mahasiswa;`, catat waktu.
   5. Cari posisi tepat sebelum bencana: `mysqlbinlog --base64-output=DECODE-ROWS -v mysql-bin.00000X | findstr/grep ...`.
   6. Restore full backup, lalu `mysqlbinlog --start-position=<dari header dump> --stop-position=<sebelum bencana> mysql-bin.* | mysql kampus_baru`.
   7. Bandingkan COUNT dan CHECKSUM dengan langkah 1.
   8. Ukur RTO sebenarnya (`time` / `Measure-Command`) dan bandingkan dengan target; tulis cara mempercepat bila meleset (mis. `--extended-insert`, menonaktifkan `unique_checks`/`foreign_key_checks` saat restore, mydumper/myloader, kompresi lebih ringan).
6. `backup/restore.sh` / `.ps1` yang mengotomatiskan langkah 6.

---

## CHECKLIST AKHIR (agent cek satu per satu dan laporkan statusnya)
- [ ] `schema.sql` berisi PK, FK, NOT NULL, UNIQUE, CHECK; migrasi untuk database lama tersedia
- [ ] `krs_mahasiswa` tepat 1.000.000 baris, tanpa baris yatim, tanpa duplikat
- [ ] Akun seed bisa login dengan password uji; ada akun belum aktif untuk demo aktivasi
- [ ] Login multi-role dengan JWT; tidak ada lagi header `X-User-Role`/`X-*-ID`
- [ ] Aktivasi akun hanya bisa sekali dan harus lolos verifikasi nomor induk + tanggal lahir
- [ ] CRUD ≥ 2 tabel (krs_mahasiswa, pembayaran_bpp, dosen_prodi, dosen_pengampu_mk, users)
- [ ] Pencarian + filter + paginasi di tabel 1 juta baris, dengan index dan bukti EXPLAIN
- [ ] Transaksi "Submit KRS" mengubah krs_mahasiswa + matakuliah + audit_log dalam satu COMMIT/ROLLBACK
- [ ] 3 halaman laporan/agregasi berjalan
- [ ] **Tidak ada ID database yang tampil di halaman mana pun**; semua tabel memakai kolom "No"
- [ ] Backend tidak memakai root; secret & kunci dari env
- [ ] Kolom `no_hp` terenkripsi; password bcrypt
- [ ] Demo SQL injection rentan vs aman; validasi input
- [ ] Trigger audit_log mencatat siapa, kapan, apa
- [ ] security.sql: ≥ 3 role, ≥ 10 GRANT, grant level kolom, WITH GRANT OPTION, REVOKE, VIEW
- [ ] docker-compose up berjalan; README lengkap; diagram arsitektur
- [ ] File JMeter (.jmx, CSV, skrip non-GUI, cek konsistensi)
- [ ] Skrip backup + rotasi + runbook recovery PITR

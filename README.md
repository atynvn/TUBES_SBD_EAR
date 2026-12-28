# SIAKAD: aplikasi perkuliahan berbasis MySQL

Tugas Besar Sistem Basis Data, Kelompok 03, kelas SS1IF-05-REG-05.

Anggota: Ataya Naveen, Reyhans Dwi Salinda Putra, Excel Tristan Handoko.

SIAKAD dipakai tiga jenis pengguna. Mahasiswa mengisi KRS dan membayar BPP, dosen memilih kelas yang diampu, dan admin menyetujui KRS serta mengelola pembayaran dan akun. Tabel terbesarnya, `detail_krs`, diisi 1.000.000 baris data fiktif.

## Daftar isi

1. [Teknologi dan arsitektur](#teknologi-dan-arsitektur)
2. [Struktur folder](#struktur-folder)
3. [Menjalankan dengan Docker](#menjalankan-dengan-docker)
4. [Menjalankan tanpa Docker](#menjalankan-tanpa-docker)
5. [Akun uji](#akun-uji)
6. [Fitur dan halaman](#fitur-dan-halaman)
7. [Basis data](#basis-data)
8. [API](#api)
9. [Stress test dengan JMeter](#stress-test-dengan-jmeter)
10. [Backup dan recovery](#backup-dan-recovery)
11. [Keamanan](#keamanan)
12. [Mengatasi masalah](#mengatasi-masalah)
13. [Tautan](#tautan)

## Teknologi dan arsitektur

| Bagian | Teknologi | Alamat |
|---|---|---|
| Frontend | React 19, Vite, React Router (disajikan Nginx di Docker) | http://localhost:3000 |
| Backend | Go 1.26, `net/http`, JWT, bcrypt | http://localhost:8080 |
| Basis data | MySQL 8.0, InnoDB, binary log ROW | localhost:3307 (Docker) |

```mermaid
flowchart LR
  U[Browser] -->|port 3000| F[Nginx + React]
  F -->|/api| B[Backend Go :8080]
  B -->|akun siakad_app| M[(MySQL 8<br>perkuliahan)]
  G[Generator Python] -->|port 3307, root| M
```

## Struktur folder

```text
.
├── backend/                     API Go
├── frontend/react-frontend/     antarmuka React
├── database/                    schema.sql, indeks, akun aplikasi, query EXPLAIN
├── skript-generator-data/       skrip_generator.py (data fiktif)
├── jmeter/                      rencana.jmx, data CSV, hasil uji
├── backup/skrip/                skrip backup dan skrip uji keamanan
├── keamanan/demo-sqli/          demo SQL Injection (terpisah dari website)
├── docker-compose.yml           aplikasi utama
├── docker-compose.backup.yml    container alat backup
└── docker-compose.sqli.yml      container demo SQL Injection
```

## Menjalankan dengan Docker

### Yang perlu dipasang

- Docker Desktop, dalam keadaan menyala.
- Python 3 untuk menjalankan generator data.
- Git dan Git Bash (di Windows). Perintah di bawah ditulis untuk Git Bash.
- Port 3000, 8080, dan 3307 harus kosong.

### Langkah 1. Ambil kode

```bash
git clone https://github.com/atynvn/TUBES_SBD_EAR.git
cd TUBES_SBD_EAR
```

### Langkah 2. Buat file `.env`

Buat file bernama `.env` di folder utama, sejajar dengan `docker-compose.yml`:

```ini
MYSQL_ROOT_PASSWORD=isi_password_root
APP_DB_PASSWORD=isi_password_aplikasi
JWT_SECRET=isi_teks_acak_minimal_16_karakter
# dua baris berikut hanya dipakai skrip uji keamanan
USER_DB_PASSWORD=isi_password_budi_siti_rina
AES_KEY=isi_64_digit_heksadesimal
```

Ganti semua nilainya. `AES_KEY` bisa dibuat dengan `openssl rand -hex 32`. Pakai huruf, angka, dan garis bawah supaya tidak bermasalah di shell. File ini sudah masuk `.gitignore`, jadi jangan dipaksa masuk ke Git.

### Langkah 3. Nyalakan aplikasi

```bash
docker compose up -d --build
docker compose ps
```

Tunggu sampai `siakad-mysql` berstatus `healthy`, dan `backend` serta `siakad-frontend` berstatus `Up`. Pada volume yang masih kosong, Docker otomatis menjalankan `schema.sql` dan membuat akun `siakad_app`.

### Langkah 4. Isi data

```bash
pip install mysql-connector-python bcrypt Faker
python skript-generator-data/skrip_generator.py --port 3307 --user root --password isi_password_root
```

> **Peringatan:** generator mengosongkan semua tabel (`TRUNCATE`) sebelum mengisinya. Jangan jalankan pada database yang datanya masih diperlukan.

Di akhir, generator mencetak pemeriksaan baris yatim (semua harus 0), jumlah kelas yang melebihi kuota (harus 0), ukuran tiap tabel, dan lama proses. Simpan keluaran ini sebagai bukti.

### Langkah 5. Buka aplikasi

1. Buka http://localhost:3000.
2. Masuk dengan salah satu [akun uji](#akun-uji).
3. Untuk memeriksa backend saja, buka http://localhost:8080/api/health.

### Mematikan aplikasi

```bash
docker compose down      # berhenti, data tetap tersimpan
docker compose down -v   # berhenti dan MENGHAPUS seluruh data database
```

## Menjalankan tanpa Docker

Perlu MySQL 8.0.16 atau lebih baru, Go 1.26, Node.js 22, dan Python 3.

1. Buat database. Baris pertama `schema.sql` adalah `DROP DATABASE`, jadi database `perkuliahan` yang lama akan hilang.

   ```bash
   mysql -u root -p < database/schema.sql
   ```

2. Buka `database/create_role.sql`, ganti password di dalamnya dengan password buatan sendiri, lalu jalankan `mysql -u root -p < database/create_role.sql`. Jangan commit password itu.

3. Isi data:

   ```bash
   pip install mysql-connector-python bcrypt Faker
   python skript-generator-data/skrip_generator.py --port 3306 --user root --password isi_password_root
   ```

4. Buat file `backend/.env`:

   ```ini
   DB_HOST=127.0.0.1
   DB_PORT=3306
   DB_USER=siakad_app
   DB_PASSWORD=password_dari_langkah_2
   DB_NAME=perkuliahan
   JWT_SECRET=isi_teks_acak_minimal_16_karakter
   ```

5. Jalankan backend:

   ```bash
   cd backend
   go run .
   ```

6. Di terminal kedua, jalankan frontend:

   ```bash
   cd frontend/react-frontend
   npm ci
   npm run dev
   ```

7. Buka http://localhost:5173. Request `/api` diteruskan Vite ke port 8080.

## Akun uji

Akun ini dibuat generator, hanya untuk pengujian di komputer sendiri.

| Peran | Username | Password |
|---|---|---|
| Admin | `admin001` sampai `admin020` | `sandi123` |
| Dosen | `d001` sampai `d245` | `sandi123` |
| Mahasiswa | NIM (kolom `nim` di tabel `mahasiswa`) | `sandi123` |

Sebagian mahasiswa angkatan 2026 sengaja belum punya password. Saat masuk, mereka diminta membuat password dulu (minimal 8 karakter).

Untuk melihat contoh NIM:

```sql
SELECT m.nim FROM mahasiswa m JOIN users u USING (id_mahasiswa)
WHERE u.password IS NOT NULL LIMIT 5;
```

## Fitur dan halaman

| Peran | Halaman | Yang bisa dilakukan |
|---|---|---|
| Semua | Login | Masuk, atau membuat password untuk akun baru |
| Mahasiswa | Isi KRS | Mencari kelas, melihat sisa kuota, mengirim KRS |
| Mahasiswa | Pembayaran BPP | Melihat tagihan, membayar, membatalkan pembayaran yang masih ditunda |
| Mahasiswa | Laporan BPP | Melihat pembayaran lunas per bulan |
| Dosen | Pilih Prodi | Memilih atau melepas prodi |
| Dosen | Pilih Mata Kuliah | Mengambil atau melepas kelas |
| Dosen | Top 10 IPK | Melihat 10 IPK tertinggi per prodi |
| Admin | Persetujuan KRS | Mencari, menyaring, menyetujui atau menolak |
| Admin | Status Pembayaran | Mengubah status pembayaran |
| Admin | Kelola Akun | Menambah, mengubah, menghapus akun |
| Admin | Laporan BPP | Rekap per bulan dan daftar yang ditunda atau gagal |

### Alur kirim KRS

Fitur ini mengubah beberapa tabel dalam satu transaksi.

```mermaid
sequenceDiagram
  participant M as Mahasiswa
  participant B as Backend
  participant D as MySQL
  M->>B: POST /api/mahasiswa/krs
  B->>D: BEGIN
  B->>D: ambil atau buat baris krs
  loop tiap kelas
    B->>D: SELECT ... FOR UPDATE (kunci kelas)
    B->>D: cek periode, kuota, mata kuliah ganda, batas SKS
    B->>D: INSERT detail_krs
  end
  B->>D: UPDATE krs menjadi diajukan
  B->>D: INSERT log_audit
  B->>D: COMMIT
  B-->>M: 201 KRS terkirim
```

Kalau salah satu pemeriksaan gagal, semua perubahan dibatalkan (`ROLLBACK`). `FOR UPDATE` membuat dua mahasiswa tidak bisa merebut kursi terakhir bersamaan.

## Basis data

Database bernama `perkuliahan`.

```mermaid
erDiagram
  fakultas ||--o{ prodi : memiliki
  prodi ||--o{ mahasiswa : berisi
  mahasiswa ||--o| users : punya
  dosen ||--o| users : punya
  admin ||--o| users : punya
  dosen ||--o{ dosen_prodi : terdaftar
  prodi ||--o{ dosen_prodi : memuat
  dosen ||--o{ dosen_pengampu_mk : mengampu
  matakuliah ||--o{ dosen_pengampu_mk : dibuka
  prodi ||--o{ dosen_pengampu_mk : menyelenggarakan
  periode_akademik ||--o{ dosen_pengampu_mk : pada
  mahasiswa ||--o{ krs : mengisi
  periode_akademik ||--o{ krs : pada
  krs ||--o{ detail_krs : berisi
  dosen_pengampu_mk ||--o{ detail_krs : diambil
  mahasiswa ||--o{ pembayaran_bpp : membayar
  periode_akademik ||--o{ pembayaran_bpp : untuk
  users |o--o{ log_audit : dicatat
```

| Tabel | Isi | Baris |
|---|---|---|
| `detail_krs` | kelas yang diambil dalam KRS | 1.000.000 |
| `pembayaran_bpp` | pembayaran BPP | 277.474 |
| `krs` | satu KRS per mahasiswa per periode | 202.575 |
| `log_audit` | catatan perubahan data | 111.192 |
| `users` | akun login | 37.265 |
| `mahasiswa` | data mahasiswa | 37.000 |
| `dosen_pengampu_mk` | kelas per periode | 27.502 |
| `dosen_prodi` | hubungan dosen dan prodi | 337 |
| `dosen` | data dosen | 245 |
| `matakuliah` | mata kuliah dan SKS | 185 |
| `admin` | data admin | 20 |
| `periode_akademik` | tahun akademik dan semester | 15 |
| `prodi` | program studi | 10 |
| `fakultas` | fakultas | 5 |

Jumlah baris berasal dari dump 20 Desember 2026. Angka berubah setelah aplikasi dipakai.

## API

Selain `/api/health`, `/api/login`, dan `/api/buat-password`, setiap request memakai header `Authorization: Bearer <token>`. Token didapat dari login dan berlaku 8 jam. Tanpa token yang sah jawabannya 401, dan peran yang salah dijawab 403.

Daftar berhalaman memakai `?page=` dan `?size=` (maksimal 50). Parameter `periode` diisi id periode, `semua`, atau dikosongkan untuk periode aktif.

| Method dan path | Fungsi |
|---|---|
| `GET /api/health` | cek server |
| `POST /api/login` | `{"username","password"}` |
| `POST /api/buat-password` | `{"username","password","konfirmasi"}` |
| `GET /api/me`, `/api/prodi`, `/api/periode` | profil dan isi dropdown |
| `GET /api/mahasiswa/kelas` | daftar kelas, filter `q` dan `prodi` |
| `GET /api/mahasiswa/krs` | KRS saya |
| `POST /api/mahasiswa/krs` | `{"kelas":[id_pengampu]}` |
| `GET /api/mahasiswa/tagihan` | total tagihan |
| `GET`, `POST /api/mahasiswa/pembayaran` | riwayat, bayar |
| `DELETE /api/mahasiswa/pembayaran/{id}` | batalkan pembayaran ditunda |
| `GET /api/mahasiswa/laporan-bpp` | laporan BPP saya |
| `GET /api/dosen/prodi` | daftar prodi |
| `PUT`, `DELETE /api/dosen/prodi/{id}` | pilih, lepas prodi |
| `GET /api/dosen/kelas` | daftar kelas |
| `POST /api/dosen/kelas/{id}/ampu` | ambil kelas |
| `POST /api/dosen/kelas/{id}/lepas` | lepas kelas |
| `GET /api/dosen/top-ipk` | 10 IPK tertinggi |
| `GET /api/admin/krs` | cari dan filter `q`, `status`, `periode` |
| `PATCH /api/admin/krs/{id}` | `{"status":"disetujui"}` atau `"ditolak"` |
| `GET /api/admin/pembayaran` | daftar pembayaran |
| `PATCH /api/admin/pembayaran/{id}` | `{"status":"ditunda"}`, `"lunas"`, atau `"gagal"` |
| `GET`, `POST /api/admin/akun` | daftar, buat akun |
| `PUT`, `DELETE /api/admin/akun/{id}` | ubah, hapus akun |
| `GET /api/admin/laporan-bpp` | rekap BPP |

Contoh login dari terminal:

```bash
curl -s http://localhost:8080/api/login -d '{"username":"admin001","password":"sandi123"}'
```

## Stress test dengan JMeter

Perlu Java 17 atau lebih baru dan Apache JMeter 5.6.3. Aplikasi harus sudah menyala dan berisi data. Jalankan hanya ke komputer sendiri.

Siapkan data uji **sebelum setiap uji** (PowerShell, dari folder utama). Skrip ini membuat 20 kelas khusus "Uji Beban JMeter", menghapus KRS hasil uji sebelumnya di kelas itu, lalu menulis tiga file CSV ke `jmeter/data/`.

```powershell
powershell -ExecutionPolicy Bypass -File jmeter\siapkan_data.ps1
```

Load test, 20 pengguna selama 10 menit:

```bash
jmeter -n -t jmeter/rencana.jmx -Jbaca=14 -Jlaporan=4 -Jtulis=2 -Jdurasi=600 \
  -Jsummariser.ignore_transaction_controller_sample_result=false \
  -Jjmeter.reportgenerator.overall_granularity=5000 \
  -l jmeter/hasil/load.jtl -e -o jmeter/hasil/load_html -f
```

Untuk stress test, ganti jumlah pengguna, pakai `-Jdurasi=120`, dan ganti nama file hasil menjadi `stress_<jumlah>`.

| Total pengguna | `-Jbaca` | `-Jlaporan` | `-Jtulis` |
|---|---|---|---|
| 10 | 7 | 2 | 1 |
| 25 | 17 | 5 | 3 |
| 50 | 35 | 10 | 5 |
| 100 | 70 | 20 | 10 |
| 200 | 140 | 40 | 20 |

### Hasil yang tersimpan

Diambil dari `jmeter/hasil/*/statistics.json`, baris Total. Kriteria lulus: p95 di bawah 2 detik dan error di bawah 1%.

| Uji | Sampel | Median (ms) | p95 (ms) | p99 (ms) | Throughput (/detik) | Error |
|---|---|---|---|---|---|---|
| Load, 20 pengguna | 5.797 | 12 | 64 | 105 | 9,69 | 0% |
| Stress 10 | 535 | 12 | 66 | 82 | 4,52 | 0% |
| Stress 25 | 1.331 | 9 | 63 | 81 | 11,21 | 0% |
| Stress 50 | 2.655 | 9 | 62 | 74 | 22,38 | 0% |
| Stress 100 | 5.239 | 8 | 63 | 78 | 44,10 | 0% |
| Stress 200 | 10.504 | 9 | 78 | 117 | 88,63 | 0% |

Sampai 200 pengguna semua tahap lulus, sehingga titik jenuh belum ditemukan. Laporan lengkap bisa dibuka lewat `index.html` di tiap folder hasil.

## Backup dan recovery

Alat backup berjalan di container terpisah, `siakad-backup`. Hasilnya disimpan di folder `tubes-backup` di luar folder proyek (sejajar dengannya).

Di Git Bash, muat `.env` dan matikan konversi path dulu, lalu nyalakan container:

```bash
set -a; . ./.env; set +a
export MSYS_NO_PATHCONV=1
docker compose -f docker-compose.yml -f docker-compose.backup.yml up -d backup
```

```bash
docker exec siakad-backup bash /skrip/backup.sh full     # full backup, 3 salinan, rotasi 14 hari
docker exec siakad-backup bash /skrip/backup.sh binlog   # salin binary log
```

```mermaid
flowchart LR
  A[Full backup] --> B[Data bertambah,<br>tercatat di binlog]
  B --> C[Bencana:<br>DROP TABLE]
  C --> D[Restore full backup]
  D --> E[Putar binlog sampai<br>sebelum DROP]
  E --> F[Cocokkan COUNT<br>dan CHECKSUM]
```

Target: RPO 1 jam (salin binlog tiap jam) dan RTO 30 menit.

Cara memulihkan (dari dalam container, `docker exec -it siakad-backup bash`). Ganti nama file dan posisi sesuai kejadian kalian:

```bash
mysql -h mysql -u root -e "SHOW BINARY LOGS"
mysql -h mysql -u root -e "SHOW BINLOG EVENTS IN 'mysql-bin.000007'"   # cari posisi sebelum kesalahan
mysql -h mysql -u root --init-command="SET SESSION sql_log_bin=0" perkuliahan < salinan1_utama/full_TANGGAL_JAM.sql
mysqlbinlog --disable-log-bin --start-position=POSISI_AWAL --stop-position=POSISI_SEBELUM_SALAH \
  binlog/mysql-bin.000007 | mysql -h mysql -u root perkuliahan
```

Posisi awal tercatat di bagian atas file full backup (`--source-data=2`).

## Keamanan

- Input pengguna dikirim ke MySQL lewat parameter (`?`), sehingga tidak dibaca sebagai perintah SQL.
- Password disimpan sebagai hash bcrypt.
- Backend memakai akun `siakad_app` dengan hak terbatas, bukan `root`.
- Perubahan data lewat aplikasi dicatat di tabel `log_audit`.
- Password dan kunci dibaca dari variabel lingkungan atau file `.env`.

### Menjalankan bukti keamanan

Siapkan container backup seperti di bagian [Backup dan recovery](#backup-dan-recovery) (muat `.env`, `export MSYS_NO_PATHCONV=1`). Jalankan berurutan:

```bash
run() { docker exec -e USER_DB_PASSWORD -e APP_DB_PASSWORD -e AES_KEY siakad-backup bash /skrip/"$@"; }

run keamanan_1_role_view.sh                 # 3 role, 3 pengguna, 2 view
run keamanan_2_uji_akses.sh siti            # ulangi untuk rina dan budi
run keamanan_3_app_revoke.sh app            # hak akun aplikasi
run keamanan_3_app_revoke.sh revoke         # REVOKE, lalu hak dikembalikan
run keamanan_4_enkripsi.sh kolom            # tambah kolom no_hp
run keamanan_4_enkripsi.sh isi              # isi nomor contoh terenkripsi (AES-256-CBC)
run keamanan_4_enkripsi.sh lihat
run keamanan_4_enkripsi.sh hash             # cek hash bcrypt
run keamanan_6_audit.sh pasang              # trigger audit
run keamanan_6_audit.sh uji
```

Pada uji akses, baris berlabel `DILARANG` memang harus menghasilkan error dari MySQL.

| Pengguna MySQL | Role | Hak singkat |
|---|---|---|
| `budi` | `r_admin` | semua hak di database `perkuliahan`, boleh memberi hak |
| `siti` | `r_operator` | mengelola KRS, status pembayaran, dan kuota kelas |
| `rina` | `r_manajer` | membaca laporan, log audit, dan daftar username |

### Demo SQL Injection

Demo ini punya versi rentan yang sengaja dibuat. Jalankan hanya di laptop sendiri dan hapus setelah selesai.

```bash
docker compose -f docker-compose.yml -f docker-compose.backup.yml -f docker-compose.sqli.yml up -d --build demo-sqli
# buka http://127.0.0.1:8090
docker rm -f siakad-demo-sqli
```

Isi username dengan `' OR '1'='1' -- ` (ada spasi di akhir). Versi rentan meloloskan login, sedangkan versi aman (prepared statement dan bcrypt) menolaknya.

## Mengatasi masalah

| Gejala | Yang perlu dilakukan |
|---|---|
| `isi MYSQL_ROOT_PASSWORD di .env` | File `.env` belum ada di folder utama, atau nilainya kosong |
| `port is already allocated` | Matikan program yang memakai port 3000, 8080, atau 3307 |
| `JWT_SECRET wajib diisi` | Isi `JWT_SECRET` minimal 16 karakter |
| `Access denied` setelah password di `.env` diganti | Volume lama masih memakai password lama. Ganti lewat `ALTER USER`, atau `docker compose down -v` bila datanya boleh hilang |
| Halaman Persetujuan KRS lambat pada database lama | Jalankan `database/tambah_indeks.sql` sekali. Database baru sudah memuat indeks ini |
| Login gagal padahal aplikasi terbuka | Generator belum dijalankan, database masih kosong |
| Melihat pesan error server | `docker compose logs backend` atau `docker compose logs mysql` |
| `USER_DB_PASSWORD belum ada` atau `AES_KEY belum ada` | Muat `.env` dengan `set -a; . ./.env; set +a`, lalu jalankan lewat fungsi `run` |
| Path `/skrip/...` berubah menjadi path Windows | `export MSYS_NO_PATHCONV=1` di Git Bash |

## Tautan

| Isi | Alamat |
|---|---|
| Repositori | https://github.com/atynvn/TUBES_SBD_EAR |
| Desain antarmuka (Figma) | https://www.figma.com/design/1xKePWOFdgceODL9Spb2Ed/Untitled?node-id=2-3 |
| Berkas pendukung (ERD, desain, bukti) | https://drive.google.com/drive/folders/1IDQrnP4cfP8KHdKXzmjPvTWdJio-cqZT |
| Video demo | belum tersedia |

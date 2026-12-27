#!/bin/bash
# Tahap 6 (BAB VII): role, pengguna, hak akses, dan view.
# Dijalankan di container siakad-backup. Aman dijalankan ulang.
# Kata sandi pengguna dibaca dari environment variable (.env), tidak ditulis di sini.
set -e
: "${USER_DB_PASSWORD:?USER_DB_PASSWORD belum ada, cek file .env}"

mysql -h mysql -u root perkuliahan <<SQL
-- 1. View: menyembunyikan kolom sensitif (7.5)
CREATE OR REPLACE VIEW v_mahasiswa_publik AS
SELECT m.nim, m.nama_lengkap, p.nama_prodi, m.tahun_masuk
FROM mahasiswa m JOIN prodi p ON p.id_prodi = m.id_prodi;

CREATE OR REPLACE VIEW v_laporan_bpp AS
SELECT pa.tahun_akademik, pa.semester, b.status_pembayaran,
       COUNT(*) AS jumlah_pembayaran, SUM(b.total_harga) AS total
FROM pembayaran_bpp b JOIN periode_akademik pa ON pa.id_periode = b.id_periode
GROUP BY pa.tahun_akademik, pa.semester, b.status_pembayaran;

-- 2. Role (7.2)
CREATE ROLE IF NOT EXISTS 'r_admin', 'r_operator', 'r_manajer';

-- 3. Hak akses ke role (7.3)
GRANT ALL PRIVILEGES ON perkuliahan.* TO 'r_admin' WITH GRANT OPTION;

GRANT SELECT ON perkuliahan.matakuliah         TO 'r_operator';
GRANT SELECT ON perkuliahan.periode_akademik   TO 'r_operator';
GRANT SELECT ON perkuliahan.v_mahasiswa_publik TO 'r_operator';
GRANT SELECT, UPDATE (kuota) ON perkuliahan.dosen_pengampu_mk TO 'r_operator';
GRANT SELECT, INSERT, UPDATE ON perkuliahan.krs TO 'r_operator';
GRANT SELECT, UPDATE (status_persetujuan, tanggal_keputusan) ON perkuliahan.detail_krs TO 'r_operator';
GRANT SELECT, UPDATE (status_pembayaran) ON perkuliahan.pembayaran_bpp TO 'r_operator';

GRANT SELECT ON perkuliahan.v_mahasiswa_publik TO 'r_manajer';
GRANT SELECT ON perkuliahan.v_laporan_bpp      TO 'r_manajer';
GRANT SELECT ON perkuliahan.log_audit          TO 'r_manajer';
GRANT SELECT (id_user, username, role) ON perkuliahan.users TO 'r_manajer';

-- 4. Pengguna, lalu role diberikan ke pengguna
CREATE USER IF NOT EXISTS 'budi'@'%' IDENTIFIED BY '${USER_DB_PASSWORD}';
CREATE USER IF NOT EXISTS 'siti'@'%' IDENTIFIED BY '${USER_DB_PASSWORD}';
CREATE USER IF NOT EXISTS 'rina'@'%' IDENTIFIED BY '${USER_DB_PASSWORD}';
GRANT 'r_admin'    TO 'budi'@'%';
GRANT 'r_operator' TO 'siti'@'%';
GRANT 'r_manajer'  TO 'rina'@'%';
SET DEFAULT ROLE 'r_admin'    TO 'budi'@'%';
SET DEFAULT ROLE 'r_operator' TO 'siti'@'%';
SET DEFAULT ROLE 'r_manajer'  TO 'rina'@'%';
SQL
echo "Role, pengguna, hak akses, dan view selesai dibuat"

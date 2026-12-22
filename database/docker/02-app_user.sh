#!/bin/bash
# Membuat akun aplikasi siakad_app di container MySQL (sama dengan create_role.sql,
# tetapi host '%' karena backend berjalan di container lain, dan password dari .env).
set -e
mysql -uroot -p"$MYSQL_ROOT_PASSWORD" <<SQL
CREATE USER IF NOT EXISTS 'siakad_app'@'%' IDENTIFIED BY '${APP_DB_PASSWORD}';
GRANT SELECT                 ON perkuliahan.*                 TO 'siakad_app'@'%';
GRANT INSERT, UPDATE         ON perkuliahan.krs               TO 'siakad_app'@'%';
GRANT INSERT, UPDATE         ON perkuliahan.detail_krs        TO 'siakad_app'@'%';
GRANT INSERT, UPDATE, DELETE ON perkuliahan.pembayaran_bpp    TO 'siakad_app'@'%';
GRANT UPDATE (id_dosen)      ON perkuliahan.dosen_pengampu_mk TO 'siakad_app'@'%';
GRANT INSERT, DELETE         ON perkuliahan.dosen_prodi       TO 'siakad_app'@'%';
GRANT INSERT, UPDATE, DELETE ON perkuliahan.users             TO 'siakad_app'@'%';
GRANT INSERT                 ON perkuliahan.log_audit         TO 'siakad_app'@'%';
FLUSH PRIVILEGES;
SQL
echo "siakad_app dibuat"
#!/bin/bash
# Uji hak akses dua arah (7.6). Pakai: bash keamanan_2_uji_akses.sh siti|rina|budi
# UPDATE yang diizinkan dibatalkan dengan ROLLBACK, jadi data tidak berubah.
: "${USER_DB_PASSWORD:?USER_DB_PASSWORD belum ada, cek file .env}"
uji() {  # uji <label> <perintah SQL>
  echo; echo "[$1] $2"
  MYSQL_PWD="$USER_DB_PASSWORD" mysql -h mysql -u "$U" -t perkuliahan -e "$2" 2>&1 && [ "$1" = BOLEH ] && echo "-> berhasil"
}
U="$1"
MYSQL_PWD="$USER_DB_PASSWORD" mysql -h mysql -u "$U" -t -e "SELECT CURRENT_USER() AS pengguna, CURRENT_ROLE() AS role_aktif;" || exit 1
case "$U" in
siti)
  uji BOLEH   "SELECT * FROM v_mahasiswa_publik LIMIT 2;"
  uji BOLEH   "START TRANSACTION; UPDATE dosen_pengampu_mk SET kuota = kuota + 1 WHERE id_pengampu = 1; SELECT ROW_COUNT() AS baris_berubah; ROLLBACK;"
  uji DILARANG "UPDATE dosen_pengampu_mk SET kode_kls = 'X' WHERE id_pengampu = 1;"
  uji DILARANG "SELECT nim, email, tanggal_lahir FROM mahasiswa LIMIT 1;"
  uji DILARANG "DROP TABLE krs;" ;;
rina)
  uji BOLEH   "SELECT * FROM v_laporan_bpp ORDER BY tahun_akademik DESC LIMIT 3;"
  uji BOLEH   "SELECT id_user, username, role FROM users LIMIT 2;"
  uji DILARANG "SELECT username, password FROM users LIMIT 2;"
  uji DILARANG "SELECT * FROM pembayaran_bpp LIMIT 1;"
  uji DILARANG "UPDATE krs SET status_pengajuan = 'diajukan' WHERE id_krs = 1;" ;;
budi)
  uji BOLEH   "SELECT nim, nama_lengkap, email FROM mahasiswa LIMIT 2;"
  uji BOLEH   "GRANT SELECT ON perkuliahan.prodi TO 'r_manajer';"
  uji BOLEH   "REVOKE SELECT ON perkuliahan.prodi FROM 'r_manajer';"
  uji DILARANG "CREATE USER 'penyusup'@'%' IDENTIFIED BY 'abc';"
  uji DILARANG "SELECT user, authentication_string FROM mysql.user;" ;;
*) echo "Pilih siti, rina, atau budi"; exit 1 ;;
esac
echo

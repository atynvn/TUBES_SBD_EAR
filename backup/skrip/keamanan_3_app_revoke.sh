#!/bin/bash
# Pakai: bash keamanan_3_app_revoke.sh app|revoke
uji() {  # uji <pengguna> <kata sandi> <SQL>
  echo; echo "[$1] $3"
  MYSQL_PWD="$2" mysql -h mysql -u "$1" -t perkuliahan -e "$3" 2>&1 && echo "-> berhasil"
}
root() { echo; echo "[root] $1"; mysql -h mysql -u root -t perkuliahan -e "$1" && echo "-> berhasil"; }
case "$1" in
app)   # 7.4 least privilege akun aplikasi
  : "${APP_DB_PASSWORD:?APP_DB_PASSWORD belum ada, cek file .env}"
  root "SHOW GRANTS FOR 'siakad_app'@'%';"
  uji siakad_app "$APP_DB_PASSWORD" "SELECT COUNT(*) AS jumlah_krs FROM krs;"
  uji siakad_app "$APP_DB_PASSWORD" "DROP TABLE krs;"
  uji siakad_app "$APP_DB_PASSWORD" "ALTER TABLE krs ADD kolom_baru INT;"
  uji siakad_app "$APP_DB_PASSWORD" "GRANT SELECT ON perkuliahan.krs TO 'siti'@'%';" ;;
revoke)  # 7.7 pencabutan hak, lalu hak dikembalikan
  : "${USER_DB_PASSWORD:?USER_DB_PASSWORD belum ada, cek file .env}"
  UBAH="START TRANSACTION; UPDATE pembayaran_bpp SET status_pembayaran = 'lunas' WHERE id_bayar = 1; SELECT status_pembayaran FROM pembayaran_bpp WHERE id_bayar = 1; ROLLBACK;"
  echo "== Sebelum REVOKE"; uji siti "$USER_DB_PASSWORD" "$UBAH"
  echo; echo "== REVOKE"; root "REVOKE UPDATE (status_pembayaran) ON perkuliahan.pembayaran_bpp FROM 'r_operator';"
  echo; echo "== Sesudah REVOKE"; uji siti "$USER_DB_PASSWORD" "$UBAH"
  uji siti "$USER_DB_PASSWORD" "SELECT id_bayar, status_pembayaran FROM pembayaran_bpp LIMIT 1;"
  echo; echo "== Hak dikembalikan"; root "GRANT UPDATE (status_pembayaran) ON perkuliahan.pembayaran_bpp TO 'r_operator';" ;;
*) echo "Pilih app atau revoke"; exit 1 ;;
esac
echo

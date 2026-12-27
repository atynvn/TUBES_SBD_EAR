#!/bin/bash
# Audit log (7.10). Pakai: bash keamanan_6_audit.sh pasang|uji
# Perubahan lewat website sudah dicatat backend (id_user). Trigger ini mencatat perubahan status
# pembayaran yang dilakukan langsung di MySQL. USER() dipakai karena CURRENT_USER() di dalam trigger
# berisi pembuat trigger (root), bukan pelakunya.
case "$1" in
pasang)
  mysql -h mysql -u root -t perkuliahan <<'SQL'
DROP TRIGGER IF EXISTS trg_audit_pembayaran;
DELIMITER //
CREATE TRIGGER trg_audit_pembayaran AFTER UPDATE ON pembayaran_bpp FOR EACH ROW
BEGIN
  IF OLD.status_pembayaran <> NEW.status_pembayaran AND USER() NOT LIKE 'siakad_app@%' THEN
    INSERT INTO log_audit (nama_tabel, aksi, data_sebelum, data_sesudah)
    VALUES ('pembayaran_bpp', 'UPDATE',
      JSON_OBJECT('id_bayar', OLD.id_bayar, 'status_pembayaran', OLD.status_pembayaran),
      JSON_OBJECT('id_bayar', NEW.id_bayar, 'status_pembayaran', NEW.status_pembayaran, 'oleh', USER()));
  END IF;
END//
DELIMITER ;
SELECT TRIGGER_NAME, EVENT_MANIPULATION, EVENT_OBJECT_TABLE, ACTION_TIMING FROM information_schema.TRIGGERS WHERE TRIGGER_SCHEMA = 'perkuliahan';
SQL
  ;;
uji)
  : "${USER_DB_PASSWORD:?USER_DB_PASSWORD belum ada, cek file .env}"
  S() { MYSQL_PWD="$USER_DB_PASSWORD" mysql -h mysql -u siti -t perkuliahan -e "$1"; }
  LAMA=$(mysql -h mysql -u root -N perkuliahan -e "SELECT status_pembayaran FROM pembayaran_bpp WHERE id_bayar = 1")
  [ -n "$LAMA" ] || { echo "Pembayaran nomor 1 tidak ditemukan"; exit 1; }
  BARU=ditunda; [ "$LAMA" = ditunda ] && BARU=lunas
  echo "== siti mengubah pembayaran nomor 1: $LAMA -> $BARU, lalu mengembalikannya"
  S "UPDATE pembayaran_bpp SET status_pembayaran = '$BARU' WHERE id_bayar = 1;"
  S "UPDATE pembayaran_bpp SET status_pembayaran = '$LAMA' WHERE id_bayar = 1;"
  mysql -h mysql -u root -t perkuliahan -e "SELECT id_log, aksi, tanggal_aktivitas, data_sebelum, data_sesudah, id_user FROM log_audit WHERE nama_tabel = 'pembayaran_bpp' ORDER BY id_log DESC LIMIT 4;"
  echo "== siti mencoba menghapus jejak"
  S "DELETE FROM log_audit;" ;;
*) echo "Pilih pasang atau uji"; exit 1 ;;
esac

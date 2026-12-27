#!/bin/bash
# Nomor HP mahasiswa, dosen, dan admin dienkripsi dengan AES-256-CBC, plus pemeriksaan hash bcrypt (7.8).
# Kunci dibaca dari environment variable AES_KEY (64 digit heksadesimal). Nomor HP adalah data contoh.
# Pakai: bash keamanan_4_enkripsi.sh kolom|isi|lihat|hash
[ ${#AES_KEY} -eq 64 ] || { echo "AES_KEY belum ada atau panjangnya bukan 64, cek file .env"; exit 1; }
db() { mysql -h mysql -u root -t --init-command="SET SESSION block_encryption_mode='aes-256-cbc', @kunci=UNHEX('$AES_KEY')" perkuliahan "$@"; }
TABEL="mahasiswa dosen admin"
case "$1" in
kolom)   # VARBINARY karena isinya hasil enkripsi (biner), bukan teks nomor HP
  for t in $TABEL; do
    if [ -z "$(mysql -h mysql -u root -N perkuliahan -e "SHOW COLUMNS FROM $t LIKE 'no_hp'")" ]; then
      db -e "ALTER TABLE $t ADD COLUMN no_hp VARBINARY(64) NULL AFTER email;" || exit 1
    fi
  done
  db -e "SELECT TABLE_NAME AS tabel, COLUMN_NAME AS kolom, COLUMN_TYPE AS tipe, IS_NULLABLE AS boleh_null FROM information_schema.COLUMNS WHERE TABLE_SCHEMA='perkuliahan' AND COLUMN_NAME='no_hp' ORDER BY TABLE_NAME;" ;;
isi)     # hanya mengisi baris yang no_hp-nya masih kosong
  for t in $TABEL; do
    # IV acak per baris disimpan di 16 byte pertama, diikuti nomor HP yang sudah dienkripsi
    db <<SQL || exit 1
START TRANSACTION;
CREATE TEMPORARY TABLE tmp_iv (id INT UNSIGNED PRIMARY KEY, iv BINARY(16) NOT NULL);
INSERT INTO tmp_iv SELECT id_$t, RANDOM_BYTES(16) FROM $t WHERE no_hp IS NULL;
UPDATE $t x JOIN tmp_iv t ON t.id = x.id_$t
SET x.no_hp = CONCAT(t.iv, AES_ENCRYPT(CONCAT('0812', LPAD(FLOOR(RAND() * 100000000), 8, '0')), @kunci, t.iv));
COMMIT;
SQL
  done
  db -e "SELECT 'mahasiswa' AS tabel, COUNT(*) AS jumlah_baris, COUNT(no_hp) AS no_hp_terisi FROM mahasiswa
    UNION ALL SELECT 'dosen', COUNT(*), COUNT(no_hp) FROM dosen
    UNION ALL SELECT 'admin', COUNT(*), COUNT(no_hp) FROM admin;" ;;
lihat)
  gabung() {  # gabung <ekspresi>: 2 baris pertama dari tiap tabel
    db -e "(SELECT 'mahasiswa' AS tabel, nim AS nomor_induk, $1 AS no_hp FROM mahasiswa ORDER BY id_mahasiswa LIMIT 2)
      UNION ALL (SELECT 'dosen', nid, $1 FROM dosen ORDER BY id_dosen LIMIT 2)
      UNION ALL (SELECT 'admin', kode_admin, $1 FROM admin ORDER BY id_admin LIMIT 2);"
  }
  echo "== Yang tersimpan di tabel (tanpa kunci)"
  gabung "HEX(no_hp)"
  echo "== Dibuka dengan kunci dari .env"
  gabung "CAST(AES_DECRYPT(SUBSTRING(no_hp, 17), @kunci, LEFT(no_hp, 16)) AS CHAR)"
  echo "== Dibuka dengan kunci yang salah"
  gabung "HEX(AES_DECRYPT(SUBSTRING(no_hp, 17), UNHEX(SHA2('kunci salah', 256)), LEFT(no_hp, 16)))" ;;
hash)
  db <<'SQL'
SELECT role, MIN(username) AS contoh_username, CONCAT(LEFT(MIN(password), 20), '...') AS contoh_hash, MIN(LENGTH(password)) AS panjang
FROM users WHERE password IS NOT NULL GROUP BY role;
SELECT COUNT(*) AS punya_password, SUM(password REGEXP '^[$]2[aby][$][0-9]{2}[$].{53}$') AS berformat_bcrypt FROM users WHERE password IS NOT NULL;
SQL
  ;;
*) echo "Pilih kolom, isi, lihat, atau hash"; exit 1 ;;
esac

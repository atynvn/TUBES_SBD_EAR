#!/usr/bin/env bash
# =====================================================================
# backup.sh  -  backup database "perkuliahan" (container siakad-mysql)
# Tugas Besar SBD, Kelompok 03
#
# CARA PAKAI (Git Bash, Docker Desktop menyala):
#   bash backup/skrip/backup.sh full     salin SELURUH database (mingguan)
#   bash backup/skrip/backup.sh binlog   salin PERUBAHAN saja (tiap jam)
#   bash backup/skrip/backup.sh cek      periksa apakah ketiga salinan sama
#
# HASIL (aturan 3-2-1, disimulasikan dengan folder berbeda):
#   D:/tubes-backup/
#     salinan1_utama/        full backup, salinan ke-1
#     salinan2_media_lain/   full backup, salinan ke-2 (media lain)
#     salinan3_offsite/      full backup, salinan ke-3 (lokasi lain)
#     salinan3_offsite/binlog/   binary log, salinan ke-2
#     binlog/                binary log, salinan ke-1
#     simulasi/              tempat bukti simulasi bencana (diisi manual)
#     backup.log             catatan setiap kali skrip berjalan
#
# Target: RPO 1 jam (binlog tiap jam), RTO 30 menit.
# =====================================================================
set -euo pipefail               # berhenti bila ada perintah yang gagal
export MSYS_NO_PATHCONV=1       # Git Bash jangan mengubah path di container

# ---------- 1. Pengaturan (boleh diubah) ----------
D="${BACKUP_DIR:-D:/tubes-backup}"     # tulis dalam bentuk D:/..., bukan /d/...
C="${CONTAINER:-siakad-mysql}"         # nama container MySQL
DB="${DB_NAME:-perkuliahan}"           # nama database
SIMPAN_FULL=14                         # umur full backup sebelum dihapus (hari)
SIMPAN_BINLOG=15                       # sedikit lebih lama dari full backup

S1="$D/salinan1_utama"
S2="${SALINAN2_DIR:-$D/salinan2_media_lain}"   # bisa diarahkan ke drive lain
S3="$D/salinan3_offsite"
B1="$D/binlog"
B3="$S3/binlog"
LOG="$D/backup.log"
KUNCI="$D/.sedang_berjalan"

mkdir -p "$S1" "$S2" "$S3" "$B1" "$B3" "$D/simulasi"

# ---------- 2. Fungsi bantu ----------
catat() { echo "$(date '+%F %T') | $*" | tee -a "$LOG"; }
gagal() { catat "GAGAL: $*"; exit 1; }

# Jalankan SQL di dalam container. Password diambil dari variabel container,
# jadi tidak pernah ditulis di file ini.
sql() {
  echo "$1" | docker exec -i "$C" sh -c 'MYSQL_PWD="$MYSQL_ROOT_PASSWORD" exec mysql -uroot -N'
}

# Sidik jari file. Dua file yang isinya sama punya sidik jari yang sama.
sidik() { sha256sum < "$1" | cut -d' ' -f1; }

# Salin ke file sementara, cocokkan, baru beri nama asli.
salin() {                       # salin <sumber> <folder tujuan>
  local nama; nama=$(basename "$1")
  cp "$1" "$2/$nama.tmp"
  [ "$(sidik "$1")" = "$(sidik "$2/$nama.tmp")" ] || gagal "salinan $nama di $2 tidak sama"
  mv -f "$2/$nama.tmp" "$2/$nama"
}

periksa_server() {
  [ "$(docker inspect -f '{{.State.Running}}' "$C" 2>/dev/null)" = "true" ] \
    || gagal "container $C tidak menyala. Jalankan: docker compose up -d"
  [ "$(sql 'SELECT @@log_bin')" = "1" ] || gagal "binary log tidak aktif"
}

# Cegah dua backup berjalan bersamaan (mis. jadwal full dan binlog bertemu).
kunci() {
  # kunci yang berumur lebih dari 3 jam dianggap sisa proses yang terputus
  find "$KUNCI" -maxdepth 0 -mmin +180 -exec rmdir {} \; 2>/dev/null || true
  local i
  for i in $(seq 1 60); do
    if mkdir "$KUNCI" 2>/dev/null; then
      trap 'kode=$?; rmdir "$KUNCI"; [ $kode -eq 0 ] || catat "BERHENTI dengan kode $kode"' EXIT
      return 0
    fi
    sleep 10
  done
  gagal "backup lain masih berjalan"
}

# ---------- 3. Full backup ----------
backup_full() {
  local nama mulai
  nama="full_$(date +%F_%H%M%S).sql"
  mulai=$(date +%s)
  catat "FULL mulai: $nama"

  # --single-transaction : hot backup, aplikasi tetap bisa dipakai (InnoDB)
  # --routines --triggers: procedure dan trigger ikut
  # --hex-blob           : kolom biner (mis. data terenkripsi) aman
  # --source-data=2      : posisi binlog dicatat di dalam file (untuk PITR)
  # --flush-logs         : binlog baru dimulai tepat saat full backup
  docker exec "$C" sh -c 'MYSQL_PWD="$MYSQL_ROOT_PASSWORD" exec mysqldump -uroot \
      --single-transaction --routines --triggers --hex-blob \
      --source-data=2 --flush-logs "$1"' sh "$DB" > "$S1/$nama.tmp"

  # Dump yang lengkap selalu diakhiri baris "Dump completed".
  tail -n 3 "$S1/$nama.tmp" | grep -q "Dump completed" || gagal "dump tidak lengkap"
  mv "$S1/$nama.tmp" "$S1/$nama"

  salin "$S1/$nama" "$S2"
  salin "$S1/$nama" "$S3"

  # Rotasi: baru dijalankan setelah backup baru terbukti berhasil.
  find "$S1" "$S2" "$S3" -maxdepth 1 -name 'full_*.sql' -mtime +"$SIMPAN_FULL" -delete

  catat "FULL selesai: $(du -h "$S1/$nama" | cut -f1), $(( $(date +%s) - mulai )) detik, 3 salinan cocok"
  grep -m1 -E "CHANGE (REPLICATION SOURCE|MASTER)" "$S1/$nama" | tee -a "$LOG" || true
}

# ---------- 4. Backup perubahan (binary log) ----------
backup_binlog() {
  local daftar nama ukuran baru=0
  sql "FLUSH BINARY LOGS"                  # tutup file yang sedang ditulis
  # semua file kecuali yang terakhir (yang terakhir masih ditulis server)
  daftar=$(sql "SHOW BINARY LOGS" | tr -d '\r' | sed '$d')

  while read -r nama ukuran _; do
    [ -n "$nama" ] || continue
    # Sudah ada tetapi ukurannya beda? Berarti database pernah dibuat ulang.
    # File lama disimpan dengan nama lain, tidak ditimpa.
    if [ -f "$B1/$nama" ] && [ "$(stat -c %s "$B1/$nama")" != "$ukuran" ]; then
      mv "$B1/$nama" "$B1/$nama.lama_$(date +%s)"
      catat "PERHATIAN: $nama lama berbeda, disimpan terpisah. Buat full backup baru."
    fi
    if [ ! -f "$B1/$nama" ]; then
      docker cp "$C:/var/lib/mysql/$nama" "$B1/$nama.tmp" < /dev/null
      [ "$(stat -c %s "$B1/$nama.tmp")" = "$ukuran" ] || gagal "ukuran $nama tidak cocok"
      mv "$B1/$nama.tmp" "$B1/$nama"
      baru=$((baru + 1))
    fi
    if [ ! -f "$B3/$nama" ] || [ "$(sidik "$B1/$nama")" != "$(sidik "$B3/$nama")" ]; then
      salin "$B1/$nama" "$B3"
    fi
  done <<< "$daftar"

  find "$B1" "$B3" -maxdepth 1 -name 'mysql-bin.*' -mtime +"$SIMPAN_BINLOG" -delete
  catat "BINLOG selesai: $baru file baru"
}

# ---------- 5. Pemeriksaan salinan ----------
cek() {
  local f n salah=0 jumlah=0
  for f in "$S1"/full_*.sql "$B1"/mysql-bin.*; do
    [ -f "$f" ] || continue
    n=$(basename "$f"); jumlah=$((jumlah + 1))
    case "$n" in
      full_*) set -- "$S2/$n" "$S3/$n" ;;
      *)      set -- "$B3/$n" ;;
    esac
    for t in "$@"; do
      if [ ! -f "$t" ] || [ "$(sidik "$f")" != "$(sidik "$t")" ]; then
        echo "BEDA atau HILANG: $t"; salah=$((salah + 1))
      fi
    done
  done
  [ "$jumlah" -gt 0 ] || gagal "belum ada file backup"
  [ "$salah" -eq 0 ] || gagal "cek: $salah salinan bermasalah"
  catat "CEK: $jumlah file, semua salinan cocok"
}

# ---------- 6. Pilih mode ----------
case "${1:-}" in
  full)   kunci; periksa_server; backup_full ;;
  binlog) kunci; periksa_server; backup_binlog ;;
  cek)    cek ;;
  *)      echo "Pakai: bash backup.sh full | binlog | cek"; exit 1 ;;
esac

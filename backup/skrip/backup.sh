#!/bin/bash
# backup.sh - backup otomatis database perkuliahan (Tahap 5).
# Dijalankan di dalam container siakad-backup:
#   docker exec siakad-backup bash /skrip/backup.sh full     (full backup + 3 salinan + rotasi)
#   docker exec siakad-backup bash /skrip/backup.sh binlog   (FLUSH LOGS + salin binary log)
# Password root dibaca dari variabel MYSQL_PWD di container.
set -euo pipefail
D=/tubes-backup
S1=$D/salinan1_utama; S2=$D/salinan2_media_lain; S3=$D/salinan3_offsite
mkdir -p "$S1" "$S2" "$S3/binlog" "$D/binlog"
log() { echo "$(date '+%F %T') $*" | tee -a "$D/backup.log"; }
trap 'log "GAGAL ${1:-}"; rm -f "$S1"/*.tmp' ERR

case "${1:-}" in
  full)
    F=full_$(date +%F_%H%M).sql
    # Ditulis ke .tmp dulu, supaya dump yang gagal di tengah tidak dikira backup yang sah
    mysqldump -h mysql -u root --single-transaction --routines --triggers \
      --source-data=2 --flush-logs perkuliahan > "$S1/$F.tmp"
    mv "$S1/$F.tmp" "$S1/$F"
    cp "$S1/$F" "$S2/"; cp "$S1/$F" "$S3/"
    cmp "$S1/$F" "$S2/$F"; cmp "$S1/$F" "$S3/$F"
    # Rotasi: hapus full backup dan salinan binlog yang lebih lama dari 14 hari
    find "$S1" "$S2" "$S3" -name 'full_*.sql' -mtime +14 -delete
    find "$D/binlog" "$S3/binlog" -name 'mysql-bin.[0-9]*' -mtime +14 -delete
    log "OK full $F $(du -h "$S1/$F" | cut -f1)"
    ;;
  binlog)
    mysql -h mysql -u root -e 'FLUSH BINARY LOGS'
    # -u: hanya file baru/berubah yang disalin; timestamps: waktu asli dipertahankan untuk rotasi
    find /var/lib/mysql -maxdepth 1 -name 'mysql-bin.[0-9]*' -mtime -14 -exec cp -u --preserve=timestamps -t "$D/binlog" {} +
    cp -u --preserve=timestamps "$D"/binlog/mysql-bin.[0-9]* "$S3/binlog/"
    log "OK binlog $(ls "$D/binlog" | wc -l) file"
    ;;
  *) echo "Pakai: backup.sh full | binlog"; exit 1 ;;
esac

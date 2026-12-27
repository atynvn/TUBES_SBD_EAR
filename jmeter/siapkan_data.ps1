# siapkan_data.ps1 - membuat data uji JMeter dari MySQL di Docker (Panduan 8.5 A).
# Jalankan dari D:\TUBES_SBD, dan ulangi sebelum setiap uji:
#   powershell -ExecutionPolicy Bypass -File jmeter\siapkan_data.ps1
$kontainer = 'siakad-mysql'
$csv = '/var/lib/mysql-files/jmeter'
$data = Join-Path $PSScriptRoot 'data'

function Cek($langkah) {
    if ($LASTEXITCODE -ne 0) { Write-Host "GAGAL: $langkah" -ForegroundColor Red; exit 1 }
}

New-Item -ItemType Directory -Force $data, (Join-Path $PSScriptRoot 'hasil') | Out-Null
docker exec $kontainer sh -c "rm -rf $csv && mkdir $csv && chown mysql $csv"
Cek 'menyiapkan folder di container (apakah Docker Desktop sudah jalan?)'
docker cp (Join-Path $PSScriptRoot 'siapkan_data.sql') "${kontainer}:/tmp/siapkan_data.sql"
Cek 'menyalin siapkan_data.sql'
# Password root dibaca dari dalam container, jadi tidak perlu diketik
docker exec $kontainer sh -c 'MYSQL_PWD=$MYSQL_ROOT_PASSWORD exec mysql -uroot --default-character-set=utf8mb4 -t < /tmp/siapkan_data.sql'
Cek 'menjalankan siapkan_data.sql'
foreach ($f in 'admin.csv', 'cari.csv', 'mahasiswa.csv') {
    docker cp "${kontainer}:$csv/$f" (Join-Path $data $f)
    Cek "menyalin $f"
    $jumlah = [IO.File]::ReadAllLines((Join-Path $data $f)).Length
    Write-Host ("{0,-15} {1,6} baris" -f $f, $jumlah)
}
Write-Host 'Data uji siap.' -ForegroundColor Green
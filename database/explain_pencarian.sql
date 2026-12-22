-- =====================================================================
-- explain_pencarian.sql  -  Bukti EXPLAIN untuk laporan Tahap 3
-- Query di bawah SAMA dengan yang dijalankan backend di halaman
-- "Persetujuan KRS" admin (search + filter + paginasi tabel detail_krs 1 juta baris).
-- Jalankan di phpMyAdmin (tab SQL) satu per satu, lalu screenshot hasilnya.
-- EXPLAIN          = rencana eksekusi (kolom type, key, rows)
-- EXPLAIN ANALYZE  = rencana + waktu sebenarnya (MySQL 8.0.18+)
-- =====================================================================
USE perkuliahan;

-- ---------------------------------------------------------------------
-- 1) Filter status, periode aktif, halaman 1 (tampilan awal halaman 8)
--    URL: GET /api/admin/krs?status=menunggu
--    Indeks yang dipakai: idx_krs_periode_status di krs, idx_detail_krs_status di detail_krs
-- ---------------------------------------------------------------------
EXPLAIN
SELECT x.id_detail FROM (
  SELECT dk.id_detail
  FROM krs k STRAIGHT_JOIN detail_krs dk ON dk.id_krs = k.id_krs
  WHERE k.id_periode = 15 AND dk.status_persetujuan = 'menunggu'
) x ORDER BY x.id_detail DESC LIMIT 8 OFFSET 0;

EXPLAIN ANALYZE
SELECT x.id_detail FROM (
  SELECT dk.id_detail
  FROM krs k STRAIGHT_JOIN detail_krs dk ON dk.id_krs = k.id_krs
  WHERE k.id_periode = 15 AND dk.status_persetujuan = 'menunggu'
) x ORDER BY x.id_detail DESC LIMIT 8 OFFSET 0;

-- 1b) Pembanding: query yang sama TANPA indeks idx_detail_krs_status.
--     Bandingkan kolom rows / waktu dengan 1) untuk menunjukkan manfaat indeks.
EXPLAIN ANALYZE
SELECT x.id_detail FROM (
  SELECT dk.id_detail
  FROM krs k STRAIGHT_JOIN detail_krs dk IGNORE INDEX (idx_detail_krs_status, uq_detail_krs)
       ON dk.id_krs = k.id_krs
  WHERE k.id_periode = 15 AND dk.status_persetujuan = 'menunggu'
) x ORDER BY x.id_detail DESC LIMIT 8 OFFSET 0;

-- ---------------------------------------------------------------------
-- 2) Cari berdasarkan awalan NIM (input berupa angka)
--    URL: GET /api/admin/krs?q=0125
--    Indeks: uq_mahasiswa_nim di mahasiswa (range scan karena LIKE 'awalan%')
-- ---------------------------------------------------------------------
EXPLAIN
SELECT dk.id_detail
FROM mahasiswa m
JOIN krs k         ON k.id_mahasiswa = m.id_mahasiswa
JOIN detail_krs dk ON dk.id_krs = k.id_krs
WHERE m.nim LIKE '0125%' AND k.id_periode = 15
ORDER BY dk.id_detail DESC LIMIT 8;

-- ---------------------------------------------------------------------
-- 3) Cari nama mahasiswa ATAU nama mata kuliah (input berupa teks)
--    URL: GET /api/admin/krs?q=budi
--    Dua cabang UNION agar tiap cabang bisa memakai indeksnya sendiri
--    (OR antar-tabel membuat MySQL tidak bisa memakai indeks sama sekali).
-- ---------------------------------------------------------------------
EXPLAIN
SELECT x.id_detail FROM (
  SELECT dk.id_detail FROM mahasiswa m
  JOIN krs k         ON k.id_mahasiswa = m.id_mahasiswa
  JOIN detail_krs dk ON dk.id_krs = k.id_krs
  WHERE m.nama_lengkap LIKE '%budi%' AND k.id_periode = 15
  UNION
  SELECT dk.id_detail FROM matakuliah mk
  JOIN dosen_pengampu_mk p ON p.id_matakuliah = mk.id_matakuliah
  JOIN detail_krs dk       ON dk.id_pengampu = p.id_pengampu
  JOIN krs k               ON k.id_krs = dk.id_krs
  WHERE mk.nama_matakuliah LIKE '%budi%' AND k.id_periode = 15
) x ORDER BY x.id_detail DESC LIMIT 8;

-- ---------------------------------------------------------------------
-- 4) Hitung total baris untuk "Halaman 1 dari N" (paginasi)
-- ---------------------------------------------------------------------
EXPLAIN ANALYZE
SELECT COUNT(*) FROM (
  SELECT dk.id_detail
  FROM krs k STRAIGHT_JOIN detail_krs dk ON dk.id_krs = k.id_krs
  WHERE k.id_periode = 15 AND dk.status_persetujuan = 'menunggu'
) x;

-- ---------------------------------------------------------------------
-- 5) Daftar indeks di tabel besar (untuk dicantumkan di laporan)
-- ---------------------------------------------------------------------
SHOW INDEX FROM detail_krs;
-- siapkan_data.sql - data uji JMeter (Panduan 8.5 A).
-- Dijalankan oleh siapkan_data.ps1. Aman diulang, dan WAJIB diulang sebelum setiap uji,
-- karena satu mahasiswa hanya bisa mengirim KRS ke mata kuliah uji satu kali.
USE perkuliahan;

-- 1. Mata kuliah dan 20 kelas khusus uji (dibuat sekali saja)
INSERT INTO matakuliah (nama_matakuliah, jumlah_sks)
SELECT 'Uji Beban JMeter', 1 FROM DUAL
WHERE NOT EXISTS (SELECT 1 FROM matakuliah WHERE nama_matakuliah = 'Uji Beban JMeter');

INSERT INTO dosen_pengampu_mk (id_dosen, id_matakuliah, id_prodi, id_periode, kode_kls, kuota)
WITH RECURSIVE n AS (SELECT 1 AS i UNION ALL SELECT i + 1 FROM n WHERE i < 20)
SELECT (SELECT MIN(id_dosen) FROM dosen), mk.id_matakuliah, (SELECT MIN(id_prodi) FROM prodi),
       pa.id_periode, CONCAT('UJI-', LPAD(n.i, 2, '0')), 300
FROM n
JOIN matakuliah mk ON mk.nama_matakuliah = 'Uji Beban JMeter'
JOIN periode_akademik pa ON pa.status_periode = 'aktif'
WHERE NOT EXISTS (SELECT 1 FROM dosen_pengampu_mk p
                  WHERE p.id_matakuliah = mk.id_matakuliah AND p.id_periode = pa.id_periode);

-- 2. Hapus KRS hasil uji sebelumnya. Hanya kelas UJI-xx, data lain tidak disentuh.
DELETE dk FROM detail_krs dk
JOIN dosen_pengampu_mk p ON p.id_pengampu = dk.id_pengampu
JOIN matakuliah mk ON mk.id_matakuliah = p.id_matakuliah
WHERE mk.nama_matakuliah = 'Uji Beban JMeter';

-- 3. admin.csv: akun admin untuk Thread Group Baca dan Laporan
SELECT username, 'sandi123' FROM users
WHERE role = 'admin' AND password IS NOT NULL
INTO OUTFILE '/var/lib/mysql-files/jmeter/admin.csv' FIELDS TERMINATED BY ',';

-- 4. cari.csv: 4.000 NIM + 1.000 nama mahasiswa yang punya KRS
(SELECT m.nim FROM mahasiswa m
 WHERE EXISTS (SELECT 1 FROM krs k WHERE k.id_mahasiswa = m.id_mahasiswa) ORDER BY RAND() LIMIT 4000)
UNION ALL
(SELECT m.nama_lengkap FROM mahasiswa m
 WHERE EXISTS (SELECT 1 FROM krs k WHERE k.id_mahasiswa = m.id_mahasiswa) ORDER BY RAND() LIMIT 1000)
ORDER BY RAND()
INTO OUTFILE '/var/lib/mysql-files/jmeter/cari.csv';

-- 5. mahasiswa.csv: 5.000 mahasiswa yang bisa login dan SKS-nya masih muat,
--    masing-masing dipasangkan dengan satu kelas uji (250 mahasiswa per kelas, kuota 300)
SELECT s.username, 'sandi123', kls.id_pengampu
FROM (
  SELECT x.username, ROW_NUMBER() OVER (ORDER BY RAND()) AS urut
  FROM (
    SELECT u.username
    FROM users u
    JOIN krs k ON k.id_mahasiswa = u.id_mahasiswa AND k.status_pengajuan = 'diajukan'
    JOIN periode_akademik pa ON pa.id_periode = k.id_periode AND pa.status_periode = 'aktif'
    JOIN detail_krs dk ON dk.id_krs = k.id_krs
    JOIN dosen_pengampu_mk p ON p.id_pengampu = dk.id_pengampu
    JOIN matakuliah mk ON mk.id_matakuliah = p.id_matakuliah
    WHERE u.password IS NOT NULL
    GROUP BY u.id_user, u.username
    HAVING SUM(IF(dk.status_persetujuan <> 'ditolak', mk.jumlah_sks, 0)) <= 23
  ) x
) s
JOIN (
  SELECT p.id_pengampu, ROW_NUMBER() OVER (ORDER BY p.id_pengampu) AS no_kls
  FROM dosen_pengampu_mk p
  JOIN matakuliah mk ON mk.id_matakuliah = p.id_matakuliah
  JOIN periode_akademik pa ON pa.id_periode = p.id_periode AND pa.status_periode = 'aktif'
  WHERE mk.nama_matakuliah = 'Uji Beban JMeter'
) kls ON kls.no_kls = 1 + (s.urut - 1) MOD 20
WHERE s.urut <= 5000
ORDER BY s.urut
INTO OUTFILE '/var/lib/mysql-files/jmeter/mahasiswa.csv' FIELDS TERMINATED BY ',';

-- 6. Ringkasan
SELECT COUNT(DISTINCT p.id_pengampu) AS kelas_uji, COUNT(dk.id_detail) AS krs_uji_tersisa
FROM dosen_pengampu_mk p
JOIN matakuliah mk ON mk.id_matakuliah = p.id_matakuliah AND mk.nama_matakuliah = 'Uji Beban JMeter'
LEFT JOIN detail_krs dk ON dk.id_pengampu = p.id_pengampu;

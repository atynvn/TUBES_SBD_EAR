-- =====================================================================
-- Langkah 2: password akun boleh kosong (NULL) = akun belum diaktivasi
-- Sesuai ide aplikasi: admin membuat username + role, password masih kosong,
-- lalu pemilik akun membuat password sendiri lewat "Aktivasi Akun".
-- Jalankan SEKALI di database kampus_baru.
-- =====================================================================

-- 1. Kolom password boleh NULL
ALTER TABLE users MODIFY password VARCHAR(255) NULL;

-- 2. Akun hasil generator memakai hash palsu (tidak bisa dipakai login).
--    Ubah menjadi NULL supaya akun-akun itu bisa diaktivasi dengan benar.
--    Akun yang sudah punya password asli (mis. mhs_1, dsn_1, adm_1) tidak berubah.
UPDATE users
SET password = NULL
WHERE password LIKE '$2b$12$testseed%';

-- 3. Cek hasil
SELECT
  SUM(password IS NULL)     AS belum_aktivasi,
  SUM(password IS NOT NULL) AS sudah_aktif
FROM users;
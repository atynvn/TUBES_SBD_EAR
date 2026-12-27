-- =====================================================================
-- schema.sql - Basis data Website Perkuliahan (Tugas Besar SBD)
-- Mengikuti ERD final: "ERD Perkuliahan untuk TUBES SBD by ataya"
-- DBMS   : MySQL 8.0.16+ (CHECK constraint aktif), engine InnoDB
-- Tabel besar (>= 1.000.000 baris): detail_krs
-- Jalankan: mysql -u root -p < database/schema.sql
--
-- Catatan: constraint yang ditandai "[tambahan]" tidak mengubah kolom
-- atau relasi di ERD, hanya mencegah data dobel/tidak valid.
-- Boleh dihapus bila tidak diinginkan.
-- =====================================================================

DROP DATABASE IF EXISTS perkuliahan;
CREATE DATABASE perkuliahan CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci;
USE perkuliahan;

-- ---------------------------------------------------------------------
-- TABEL MASTER / REFERENSI
-- ---------------------------------------------------------------------

CREATE TABLE fakultas (
  id_fakultas   INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  nama_fakultas VARCHAR(100) NOT NULL,
  CONSTRAINT uq_fakultas_nama UNIQUE (nama_fakultas)
) ENGINE=InnoDB;

CREATE TABLE prodi (
  id_prodi    INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  nama_prodi  VARCHAR(100) NOT NULL,
  id_fakultas INT UNSIGNED NOT NULL,
  CONSTRAINT uq_prodi_nama UNIQUE (nama_prodi),
  CONSTRAINT fk_prodi_fakultas FOREIGN KEY (id_fakultas)
    REFERENCES fakultas (id_fakultas)
) ENGINE=InnoDB;

CREATE TABLE periode_akademik (
  id_periode     INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  tahun_akademik CHAR(9) NOT NULL,                          -- contoh '2026/2027'
  semester       ENUM('ganjil','genap') NOT NULL,
  tanggal_mulai  DATE NOT NULL,
  tanggal_selesai DATE NOT NULL,
  status_periode ENUM('aktif','nonaktif') NOT NULL DEFAULT 'nonaktif',
  CONSTRAINT uq_periode UNIQUE (tahun_akademik, semester),  -- [tambahan]
  CONSTRAINT ck_periode_format CHECK (tahun_akademik REGEXP '^[0-9]{4}/[0-9]{4}$'),
  CONSTRAINT ck_periode_tanggal CHECK (tanggal_selesai >= tanggal_mulai)
) ENGINE=InnoDB;

CREATE TABLE admin (
  id_admin      INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  kode_admin    VARCHAR(20)  NOT NULL,
  nama_lengkap  VARCHAR(100) NOT NULL,
  jenis_kelamin ENUM('L','P') NOT NULL,
  tanggal_lahir DATE NOT NULL,
  kota_asal     VARCHAR(50),
  email         VARCHAR(100) NOT NULL,
  no_hp         VARBINARY(64) NULL,
  CONSTRAINT uq_admin_kode  UNIQUE (kode_admin),
  CONSTRAINT uq_admin_email UNIQUE (email)
) ENGINE=InnoDB;

CREATE TABLE dosen (
  id_dosen      INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  nid           VARCHAR(20)  NOT NULL,
  nama_lengkap  VARCHAR(100) NOT NULL,
  jenis_kelamin ENUM('L','P') NOT NULL,
  kode_dosen    VARCHAR(10)  NOT NULL,
  tanggal_lahir DATE NOT NULL,
  kota_asal     VARCHAR(50),
  email         VARCHAR(100) NOT NULL,
  no_hp         VARBINARY(64) NULL,
  CONSTRAINT uq_dosen_nid   UNIQUE (nid),
  CONSTRAINT uq_dosen_kode  UNIQUE (kode_dosen),
  CONSTRAINT uq_dosen_email UNIQUE (email)
) ENGINE=InnoDB;

CREATE TABLE mahasiswa (
  id_mahasiswa  INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  nim           CHAR(10)     NOT NULL,
  nama_lengkap  VARCHAR(100) NOT NULL,
  ipk           DECIMAL(3,2) NOT NULL DEFAULT 0.00,
  jenis_kelamin ENUM('L','P') NOT NULL,
  tanggal_lahir DATE NOT NULL,
  kota_asal     VARCHAR(50),
  tahun_masuk   YEAR NOT NULL,
  email         VARCHAR(100) NOT NULL,
  no_hp         VARBINARY(64) NULL,
  id_prodi      INT UNSIGNED NOT NULL,
  CONSTRAINT uq_mahasiswa_nim   UNIQUE (nim),
  CONSTRAINT uq_mahasiswa_email UNIQUE (email),
  CONSTRAINT fk_mahasiswa_prodi FOREIGN KEY (id_prodi) REFERENCES prodi (id_prodi),
  CONSTRAINT ck_mahasiswa_ipk CHECK (ipk BETWEEN 0.00 AND 4.00),
  INDEX idx_mahasiswa_prodi_ipk (id_prodi, ipk)              -- laporan top 10 IPK per prodi
) ENGINE=InnoDB;

CREATE TABLE users (
  id_user      INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  username     VARCHAR(50)  NOT NULL,
  password     VARCHAR(255) NULL,      -- hash bcrypt; NULL sampai user membuat password sendiri
  role         ENUM('mahasiswa','dosen','admin') NOT NULL,
  id_mahasiswa INT UNSIGNED NULL,
  id_dosen     INT UNSIGNED NULL,
  id_admin     INT UNSIGNED NULL,
  CONSTRAINT uq_users_username UNIQUE (username),
  -- relasi 1:1 akun dengan profil
  CONSTRAINT uq_users_mahasiswa UNIQUE (id_mahasiswa),
  CONSTRAINT uq_users_dosen     UNIQUE (id_dosen),
  CONSTRAINT uq_users_admin     UNIQUE (id_admin),
  CONSTRAINT fk_users_mahasiswa FOREIGN KEY (id_mahasiswa) REFERENCES mahasiswa (id_mahasiswa),
  CONSTRAINT fk_users_dosen     FOREIGN KEY (id_dosen)     REFERENCES dosen (id_dosen),
  CONSTRAINT fk_users_admin     FOREIGN KEY (id_admin)     REFERENCES admin (id_admin),
  -- [tambahan] tepat satu profil terisi, sesuai role
  CONSTRAINT ck_users_role CHECK (
       (role = 'mahasiswa' AND id_mahasiswa IS NOT NULL AND id_dosen IS NULL AND id_admin IS NULL)
    OR (role = 'dosen'     AND id_dosen     IS NOT NULL AND id_mahasiswa IS NULL AND id_admin IS NULL)
    OR (role = 'admin'     AND id_admin     IS NOT NULL AND id_mahasiswa IS NULL AND id_dosen IS NULL)
  )
) ENGINE=InnoDB;

CREATE TABLE matakuliah (
  id_matakuliah   INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  nama_matakuliah VARCHAR(100) NOT NULL,
  jumlah_sks      TINYINT UNSIGNED NOT NULL,
  CONSTRAINT uq_matakuliah_nama UNIQUE (nama_matakuliah),
  CONSTRAINT ck_matakuliah_sks CHECK (jumlah_sks BETWEEN 1 AND 6)
) ENGINE=InnoDB;

-- ---------------------------------------------------------------------
-- TABEL PENGHUBUNG
-- ---------------------------------------------------------------------

CREATE TABLE dosen_prodi (
  id_dp    INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  id_dosen INT UNSIGNED NOT NULL,
  id_prodi INT UNSIGNED NOT NULL,
  CONSTRAINT uq_dosen_prodi UNIQUE (id_dosen, id_prodi),     -- [tambahan]
  CONSTRAINT fk_dp_dosen FOREIGN KEY (id_dosen) REFERENCES dosen (id_dosen),
  CONSTRAINT fk_dp_prodi FOREIGN KEY (id_prodi) REFERENCES prodi (id_prodi)
) ENGINE=InnoDB;

-- Satu baris = satu kelas mata kuliah yang diajar seorang dosen pada satu periode
CREATE TABLE dosen_pengampu_mk (
  id_pengampu   INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  id_dosen      INT UNSIGNED NOT NULL,
  id_matakuliah INT UNSIGNED NOT NULL,
  id_prodi      INT UNSIGNED NOT NULL,
  id_periode    INT UNSIGNED NOT NULL,
  kode_kls      VARCHAR(10) NOT NULL,                        -- contoh 'IF-48-01'
  kuota         SMALLINT UNSIGNED NOT NULL,
  -- [tambahan] satu kode kelas per mata kuliah per periode
  CONSTRAINT uq_pengampu_kelas UNIQUE (id_matakuliah, id_periode, kode_kls),
  CONSTRAINT fk_pengampu_dosen   FOREIGN KEY (id_dosen)      REFERENCES dosen (id_dosen),
  CONSTRAINT fk_pengampu_mk      FOREIGN KEY (id_matakuliah) REFERENCES matakuliah (id_matakuliah),
  CONSTRAINT fk_pengampu_prodi   FOREIGN KEY (id_prodi)      REFERENCES prodi (id_prodi),
  CONSTRAINT fk_pengampu_periode FOREIGN KEY (id_periode)    REFERENCES periode_akademik (id_periode),
  CONSTRAINT ck_pengampu_kuota CHECK (kuota > 0),
  INDEX idx_pengampu_periode_prodi (id_periode, id_prodi)
) ENGINE=InnoDB;

-- ---------------------------------------------------------------------
-- TABEL TRANSAKSI
-- ---------------------------------------------------------------------

-- Header KRS: satu per mahasiswa per periode
CREATE TABLE krs (
  id_krs           BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  tanggal_submit   DATETIME NULL,                            
  status_pengajuan ENUM('draf','diajukan') NOT NULL DEFAULT 'draf',
  id_mahasiswa     INT UNSIGNED NOT NULL,
  id_periode       INT UNSIGNED NOT NULL,
  CONSTRAINT uq_krs_mahasiswa_periode UNIQUE (id_mahasiswa, id_periode),  -- [tambahan]
  CONSTRAINT fk_krs_mahasiswa FOREIGN KEY (id_mahasiswa) REFERENCES mahasiswa (id_mahasiswa),
  CONSTRAINT fk_krs_periode   FOREIGN KEY (id_periode)   REFERENCES periode_akademik (id_periode),
  CONSTRAINT ck_krs_submit CHECK (status_pengajuan = 'draf' OR tanggal_submit IS NOT NULL),
  INDEX idx_krs_periode_status (id_periode, status_pengajuan)
) ENGINE=InnoDB;

-- Detail KRS: TABEL BESAR (>= 1.000.000 baris), satu baris per kelas yang diambil
CREATE TABLE detail_krs (
  id_detail          BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  status_persetujuan ENUM('menunggu','disetujui','ditolak') NOT NULL DEFAULT 'menunggu',
  tanggal_keputusan  DATETIME NULL,
  id_krs             BIGINT UNSIGNED NOT NULL,
  id_pengampu        INT UNSIGNED NOT NULL,
  CONSTRAINT uq_detail_krs UNIQUE (id_krs, id_pengampu),     -- [tambahan] kelas tidak diambil dua kali
  CONSTRAINT fk_detail_krs      FOREIGN KEY (id_krs)      REFERENCES krs (id_krs) ON DELETE CASCADE,
  CONSTRAINT fk_detail_pengampu FOREIGN KEY (id_pengampu) REFERENCES dosen_pengampu_mk (id_pengampu),
  -- keputusan admin selalu punya tanggal
  CONSTRAINT ck_detail_keputusan CHECK (
       (status_persetujuan = 'menunggu'  AND tanggal_keputusan IS NULL)
    OR (status_persetujuan <> 'menunggu' AND tanggal_keputusan IS NOT NULL)
  ),
  INDEX idx_detail_status_tanggal (status_persetujuan, tanggal_keputusan),
  INDEX idx_detail_pengampu_status (id_pengampu, status_persetujuan),
  INDEX idx_detail_krs_status (id_krs, status_persetujuan)
) ENGINE=InnoDB;

CREATE TABLE pembayaran_bpp (
  id_bayar          BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  tanggal_bayar     DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  status_pembayaran ENUM('ditunda','lunas','gagal') NOT NULL DEFAULT 'ditunda',
  total_harga       DECIMAL(12,2) NOT NULL,
  id_mahasiswa      INT UNSIGNED NOT NULL,
  id_periode        INT UNSIGNED NOT NULL,
  CONSTRAINT fk_bayar_mahasiswa FOREIGN KEY (id_mahasiswa) REFERENCES mahasiswa (id_mahasiswa),
  CONSTRAINT fk_bayar_periode   FOREIGN KEY (id_periode)   REFERENCES periode_akademik (id_periode),
  CONSTRAINT ck_bayar_total CHECK (total_harga > 0),
  INDEX idx_bayar_status_tanggal (status_pembayaran, tanggal_bayar),  -- laporan per bulan
  INDEX idx_bayar_mahasiswa_tanggal (id_mahasiswa, tanggal_bayar)
) ENGINE=InnoDB;

-- ---------------------------------------------------------------------
-- TABEL LOG
-- ---------------------------------------------------------------------

CREATE TABLE log_audit (
  id_log            BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  nama_tabel        VARCHAR(64) NOT NULL,
  aksi              ENUM('INSERT','UPDATE','DELETE') NOT NULL,
  tanggal_aktivitas DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  data_sebelum      JSON NULL,
  data_sesudah      JSON NULL,
  id_user           INT UNSIGNED NULL,
  CONSTRAINT fk_log_user FOREIGN KEY (id_user) REFERENCES users (id_user),
  INDEX idx_log_tabel_tanggal (nama_tabel, tanggal_aktivitas)
) ENGINE=InnoDB;

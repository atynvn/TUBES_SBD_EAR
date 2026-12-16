-- =====================================================================
-- Langkah 4: tabel audit_log
-- Dipakai oleh fitur transaksi "Submit KRS": dalam SATU transaksi,
-- backend menulis ke krs_mahasiswa DAN ke audit_log.
-- Tabel ini juga memenuhi syarat Tahap 6 (audit: siapa, kapan, apa).
-- Jalankan SEKALI di database kampus_baru.
-- =====================================================================

CREATE TABLE IF NOT EXISTS audit_log (
  id_log      BIGINT       NOT NULL AUTO_INCREMENT,
  waktu       DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
  pelaku      VARCHAR(60)  NOT NULL,              -- username yang melakukan aksi
  tabel       VARCHAR(60)  NOT NULL,              -- tabel yang diubah
  aksi        ENUM('INSERT','UPDATE','DELETE') NOT NULL,
  keterangan  VARCHAR(255) NOT NULL,              -- ringkasan aksi
  data        JSON         NULL,                  -- rincian perubahan
  PRIMARY KEY (id_log),
  KEY idx_audit_tabel_waktu (tabel, waktu),
  KEY idx_audit_pelaku (pelaku)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- Index untuk mempercepat pengecekan KRS per mahasiswa per semester
-- (dipakai di dalam transaksi Submit KRS, tabel krs_mahasiswa berisi 1 juta baris)
CREATE INDEX idx_krs_mhs_semester ON krs_mahasiswa (id_mahasiswa, tingkat_semester);

-- Cek
SHOW TABLES LIKE 'audit_log';
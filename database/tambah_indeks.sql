-- tambah_indeks.sql - jalankan SEKALI pada database yang sudah di-import sebelum 20 Des 2026.
-- Mempercepat halaman Persetujuan KRS saat difilter status (dari sekitar 1 detik ke 0,1 detik).
USE perkuliahan;
ALTER TABLE detail_krs ADD INDEX idx_detail_krs_status (id_krs, status_persetujuan);

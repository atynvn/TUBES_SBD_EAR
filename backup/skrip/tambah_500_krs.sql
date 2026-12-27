-- tambah_500_krs.sql - 500 KRS baru setelah full backup (Tahap 5, simulasi bencana).
-- Mahasiswa yang belum punya KRS pada periode aktif masing-masing mendapat 1 KRS berisi 1 kelas.
START TRANSACTION;

SET @periode = (SELECT id_periode FROM periode_akademik WHERE status_periode = 'aktif' LIMIT 1);
SET @krs_terakhir = (SELECT MAX(id_krs) FROM krs);

INSERT INTO krs (tanggal_submit, status_pengajuan, id_mahasiswa, id_periode)
SELECT NOW(), 'diajukan', m.id_mahasiswa, @periode
FROM mahasiswa m
WHERE NOT EXISTS (SELECT 1 FROM krs k WHERE k.id_mahasiswa = m.id_mahasiswa AND k.id_periode = @periode)
ORDER BY m.id_mahasiswa DESC
LIMIT 500;

INSERT INTO detail_krs (id_krs, id_pengampu)
SELECT k.id_krs, (SELECT MIN(p.id_pengampu) FROM dosen_pengampu_mk p
                  WHERE p.id_periode = @periode AND p.id_prodi = m.id_prodi)
FROM krs k JOIN mahasiswa m ON m.id_mahasiswa = k.id_mahasiswa
WHERE k.id_krs > @krs_terakhir AND k.id_periode = @periode;

COMMIT;

SELECT COUNT(*) AS krs_baru FROM krs WHERE id_krs > @krs_terakhir;
SELECT COUNT(*) AS detail_krs_baru FROM detail_krs WHERE id_krs > @krs_terakhir;

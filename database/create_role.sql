CREATE USER IF NOT EXISTS 'siakad_app'@'localhost' IDENTIFIED BY 'PasswordYangSusah#1';
CREATE USER IF NOT EXISTS 'siakad_app'@'127.0.0.1' IDENTIFIED BY 'PasswordYangSusah#1';

GRANT SELECT ON perkuliahan.* TO 'siakad_app'@'localhost', 'siakad_app'@'127.0.0.1';
GRANT INSERT, UPDATE         ON perkuliahan.krs               TO 'siakad_app'@'localhost', 'siakad_app'@'127.0.0.1';
GRANT INSERT, UPDATE         ON perkuliahan.detail_krs        TO 'siakad_app'@'localhost', 'siakad_app'@'127.0.0.1';
GRANT INSERT, UPDATE, DELETE ON perkuliahan.pembayaran_bpp    TO 'siakad_app'@'localhost', 'siakad_app'@'127.0.0.1';
GRANT UPDATE (id_dosen)      ON perkuliahan.dosen_pengampu_mk TO 'siakad_app'@'localhost', 'siakad_app'@'127.0.0.1';
GRANT INSERT, DELETE         ON perkuliahan.dosen_prodi       TO 'siakad_app'@'localhost', 'siakad_app'@'127.0.0.1';
GRANT INSERT, UPDATE, DELETE ON perkuliahan.users             TO 'siakad_app'@'localhost', 'siakad_app'@'127.0.0.1';
GRANT INSERT                 ON perkuliahan.log_audit         TO 'siakad_app'@'localhost', 'siakad_app'@'127.0.0.1';
FLUSH PRIVILEGES;
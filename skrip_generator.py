import random
import time
from datetime import datetime, timedelta

import mysql.connector
from faker import Faker

# ==========================================
# KONFIGURASI KONEKSI & TARGET JUMLAH BARIS
# ==========================================
DB_CONFIG = {
    "host": "localhost",
    "port": 3306,
    "user": "root",
    "password": "",
    "database": "kampus_baru",
    "autocommit": False,
}

COUNTS = {
    "fakultas": 5,
    "prodi": 10,
    "matakuliah": 3000,
    "dosen": 3500,
    "admin": 3000,
    "mahasiswa": 25000,
    "dosen_prodi": 4000,
    "dosen_pengampu_mk": 6000,
    "users": 31500,  # 25.000 mhs + 3.500 dosen + 3.000 admin
    "pembayaran_bpp": 50000,
    "krs_mahasiswa": 1000000,
}

BATCH_SIZE = 10000
SEED = 20261212

fake = Faker("id_ID")
Faker.seed(SEED)
random.seed(SEED)


def exec_batch(cursor, conn, sql, rows, batch_size=BATCH_SIZE):
    start = time.perf_counter()
    total = len(rows)
    for i in range(0, total, batch_size):
        chunk = rows[i : i + batch_size]
        cursor.executemany(sql, chunk)
        conn.commit()
    elapsed = time.perf_counter() - start
    return total, elapsed


def seed_fakultas(cursor, conn):
    nama_fakultas_list = [
        "Fakultas Ilmu Komputer",
        "Fakultas Ekonomi dan Bisnis",
        "Fakultas Teknik",
        "Fakultas Ilmu Sosial dan Humaniora",
        "Fakultas Sains dan Matematika",
    ]
    rows = [(nama,) for nama in nama_fakultas_list[: COUNTS["fakultas"]]]
    sql = "INSERT INTO fakultas (nama_fakultas) VALUES (%s)"
    total, elapsed = exec_batch(cursor, conn, sql, rows)

    cursor.execute("SELECT id_fakultas FROM fakultas ORDER BY id_fakultas")
    ids = [r[0] for r in cursor.fetchall()]
    print(f"[fakultas] {total} baris | {elapsed:.3f}s")
    return ids


def seed_prodi(cursor, conn, fakultas_ids):
    # Maksimal 2 prodi per fakultas (5 fakultas * 2 = 10 prodi)
    prodi_plan = [
        ("Teknik Informatika", fakultas_ids[0]),
        ("Sistem Informasi", fakultas_ids[0]),
        ("Akuntansi", fakultas_ids[1]),
        ("Manajemen", fakultas_ids[1]),
        ("Teknik Elektro", fakultas_ids[2]),
        ("Teknik Sipil", fakultas_ids[2]),
        ("Ilmu Komunikasi", fakultas_ids[3]),
        ("Hubungan Internasional", fakultas_ids[3]),
        ("Matematika", fakultas_ids[4]),
        ("Statistika", fakultas_ids[4]),
    ]
    rows = prodi_plan[: COUNTS["prodi"]]
    sql = "INSERT INTO prodi (nama_prodi, id_fakultas) VALUES (%s, %s)"
    total, elapsed = exec_batch(cursor, conn, sql, rows)

    cursor.execute("SELECT id_prodi FROM prodi ORDER BY id_prodi")
    ids = [r[0] for r in cursor.fetchall()]
    print(f"[prodi] {total} baris | {elapsed:.3f}s")
    return ids


def seed_matakuliah(cursor, conn):
    basis_mk = [
        "Algoritma dan Pemrograman",
        "Struktur Data",
        "Basis Data",
        "Sistem Operasi",
        "Jaringan Komputer",
        "Rekayasa Perangkat Lunak",
        "Kecerdasan Buatan",
        "Pengantar Akuntansi",
        "Ekonomi Mikro",
        "Statistika Dasar",
        "Kalkulus",
        "Metode Penelitian",
        "Manajemen Proyek",
        "Keamanan Informasi",
        "Pemrograman Web",
    ]
    sks_choices = [2, 3, 4]
    sks_weights = [0.20, 0.60, 0.20]  # Distribusi tidak seragam, dominan 3 SKS

    rows = []
    for i in range(1, COUNTS["matakuliah"] + 1):
        base = basis_mk[(i - 1) % len(basis_mk)]
        kode = f"MK{i:04d}"
        nama_mk = f"{base} ({kode})"
        sks = random.choices(sks_choices, weights=sks_weights, k=1)[0]
        rows.append((nama_mk, sks))

    sql = "INSERT INTO matakuliah (nama_matakuliah, jumlah_sks) VALUES (%s, %s)"
    total, elapsed = exec_batch(cursor, conn, sql, rows)

    cursor.execute("SELECT id_matakuliah FROM matakuliah ORDER BY id_matakuliah")
    ids = [r[0] for r in cursor.fetchall()]
    print(f"[matakuliah] {total} baris | {elapsed:.3f}s")
    return ids


def seed_dosen(cursor, conn):
    kota_pool = [
        "Surabaya",
        "Malang",
        "Bandung",
        "Jakarta",
        "Yogyakarta",
        "Semarang",
        "Medan",
        "Makassar",
    ]
    kota_weights = [0.25, 0.18, 0.15, 0.15, 0.10, 0.07, 0.05, 0.05]

    rows = []
    for i in range(1, COUNTS["dosen"] + 1):
        jk = random.choices(["L", "P"], weights=[0.54, 0.46], k=1)[0]
        nama = fake.name_male() if jk == "L" else fake.name_female()
        nid = f"00{1970 + (i % 30)}{i:06d}"
        kode_dosen = f"DSN{i:05d}"
        tgl_lahir = fake.date_between(start_date="-58y", end_date="-26y")
        kota = random.choices(kota_pool, weights=kota_weights, k=1)[0]
        email = f"dosen{i:05d}@kampus.ac.id"
        rows.append((nid, nama, jk, kode_dosen, tgl_lahir, kota, email))

    sql = """
        INSERT INTO dosen
            (nid, nama_lengkap, jenis_kelamin, kode_dosen, tanggal_lahir, kota_asal, email)
        VALUES (%s, %s, %s, %s, %s, %s, %s)
    """
    total, elapsed = exec_batch(cursor, conn, sql, rows)

    cursor.execute("SELECT id_dosen FROM dosen ORDER BY id_dosen")
    ids = [r[0] for r in cursor.fetchall()]
    print(f"[dosen] {total} baris | {elapsed:.3f}s")
    return ids


def seed_admin(cursor, conn):
    kota_pool = [
        "Surabaya",
        "Malang",
        "Bandung",
        "Jakarta",
        "Yogyakarta",
        "Sidoarjo",
        "Bekasi",
    ]
    kota_weights = [0.28, 0.16, 0.14, 0.16, 0.10, 0.08, 0.08]

    rows = []
    for i in range(1, COUNTS["admin"] + 1):
        jk = random.choices(["L", "P"], weights=[0.48, 0.52], k=1)[0]
        nama = fake.name_male() if jk == "L" else fake.name_female()
        kode_admin = f"ADM{i:05d}"
        tgl_lahir = fake.date_between(start_date="-52y", end_date="-21y")
        kota = random.choices(kota_pool, weights=kota_weights, k=1)[0]
        email = f"admin{i:05d}@kampus.ac.id"
        rows.append((kode_admin, nama, jk, tgl_lahir, kota, email))

    sql = """
        INSERT INTO admin
            (kode_admin, nama_lengkap, jenis_kelamin, tanggal_lahir, kota_asal, email)
        VALUES (%s, %s, %s, %s, %s, %s)
    """
    total, elapsed = exec_batch(cursor, conn, sql, rows)

    cursor.execute("SELECT id_admin FROM admin ORDER BY id_admin")
    ids = [r[0] for r in cursor.fetchall()]
    print(f"[admin] {total} baris | {elapsed:.3f}s")
    return ids


def seed_mahasiswa(cursor, conn, prodi_ids):
    tahun_pool = [2021, 2022, 2023, 2024, 2025, 2026]
    tahun_weights = [0.06, 0.12, 0.20, 0.24, 0.22, 0.16]

    # Distribusi prodi tidak seragam (beberapa prodi lebih diminati)
    prodi_weights = [0.18, 0.15, 0.12, 0.12, 0.09, 0.08, 0.08, 0.06, 0.06, 0.06][
        : len(prodi_ids)
    ]

    kota_pool = [
        "Surabaya",
        "Malang",
        "Sidoarjo",
        "Gresik",
        "Bandung",
        "Jakarta",
        "Yogyakarta",
        "Bali",
    ]
    kota_weights = [0.26, 0.16, 0.14, 0.08, 0.10, 0.11, 0.08, 0.07]

    # Klaster IPK realistis (dominan 2.80 - 3.70)
    ipk_bands = [
        (1.80, 2.49, 0.05),
        (2.50, 2.99, 0.22),
        (3.00, 3.59, 0.53),
        (3.60, 4.00, 0.20),
    ]
    band_lows = [b[0] for b in ipk_bands]
    band_highs = [b[1] for b in ipk_bands]
    band_weights = [b[2] for b in ipk_bands]

    rows = []
    for i in range(1, COUNTS["mahasiswa"] + 1):
        jk = random.choices(["L", "P"], weights=[0.52, 0.48], k=1)[0]
        nama = fake.name_male() if jk == "L" else fake.name_female()
        tahun_masuk = random.choices(tahun_pool, weights=tahun_weights, k=1)[0]
        id_prodi = random.choices(prodi_ids, weights=prodi_weights, k=1)[0]

        nim = f"{tahun_masuk}{id_prodi:02d}{i:06d}"
        idx_band = random.choices(range(len(ipk_bands)), weights=band_weights, k=1)[0]
        ipk = round(random.uniform(band_lows[idx_band], band_highs[idx_band]), 2)

        tgl_lahir = fake.date_between(start_date="-25y", end_date="-17y")
        kota = random.choices(kota_pool, weights=kota_weights, k=1)[0]
        email = f"mhs{i:06d}@student.kampus.ac.id"

        rows.append((nim, nama, ipk, jk, tgl_lahir, kota, tahun_masuk, email, id_prodi))

    sql = """
        INSERT INTO mahasiswa
            (nim, nama_lengkap, ipk, jenis_kelamin, tanggal_lahir, kota_asal, tahun_masuk, email, id_prodi)
        VALUES (%s, %s, %s, %s, %s, %s, %s, %s, %s)
    """
    total, elapsed = exec_batch(cursor, conn, sql, rows)

    cursor.execute("SELECT id_mahasiswa FROM mahasiswa ORDER BY id_mahasiswa")
    ids = [r[0] for r in cursor.fetchall()]
    print(f"[mahasiswa] {total} baris | {elapsed:.3f}s")
    return ids


def seed_dosen_prodi(cursor, conn, dosen_ids, prodi_ids):
    seen = set()
    rows = []
    prodi_weights = list(range(len(prodi_ids), 0, -1))

    while len(rows) < COUNTS["dosen_prodi"]:
        d_id = random.choice(dosen_ids)
        p_id = random.choices(prodi_ids, weights=prodi_weights, k=1)[0]
        pair = (d_id, p_id)
        if pair not in seen:
            seen.add(pair)
            rows.append(pair)

    sql = "INSERT INTO dosen_prodi (id_dosen, id_prodi) VALUES (%s, %s)"
    total, elapsed = exec_batch(cursor, conn, sql, rows)
    print(f"[dosen_prodi] {total} baris | {elapsed:.3f}s")


def seed_dosen_pengampu_mk(cursor, conn, dosen_ids, mk_ids):
    seen = set()
    rows = []
    # Sebagian kecil dosen lebih banyak mengampu MK
    dosen_weights = [3.0 if idx % 10 == 0 else 1.0 for idx in range(len(dosen_ids))]

    while len(rows) < COUNTS["dosen_pengampu_mk"]:
        d_id = random.choices(dosen_ids, weights=dosen_weights, k=1)[0]
        mk_id = random.choice(mk_ids)
        pair = (d_id, mk_id)
        if pair not in seen:
            seen.add(pair)
            rows.append(pair)

    sql = "INSERT INTO dosen_pengampu_mk (id_dosen, id_matakuliah) VALUES (%s, %s)"
    total, elapsed = exec_batch(cursor, conn, sql, rows)
    print(f"[dosen_pengampu_mk] {total} baris | {elapsed:.3f}s")


def seed_users(cursor, conn, mhs_ids, dosen_ids, admin_ids):
    # Placeholder hash bcrypt-like format untuk data uji (di Tahap 6 gunakan bcrypt/argon2 asli)
    dummy_hash = "$2b$12$testseedhashforkampusbaru123456789012345678901234567890"
    rows = []

    for m_id in mhs_ids:
        rows.append((f"mhs_{m_id}", dummy_hash, "mahasiswa", m_id, None, None))

    for d_id in dosen_ids:
        rows.append((f"dsn_{d_id}", dummy_hash, "dosen", None, d_id, None))

    for a_id in admin_ids:
        rows.append((f"adm_{a_id}", dummy_hash, "admin", None, None, a_id))

    rows = rows[: COUNTS["users"]]
    sql = """
        INSERT INTO users
            (username, password, role, id_mahasiswa, id_dosen, id_admin)
        VALUES (%s, %s, %s, %s, %s, %s)
    """
    total, elapsed = exec_batch(cursor, conn, sql, rows)
    print(f"[users] {total} baris | {elapsed:.3f}s")


def seed_pembayaran_bpp(cursor, conn, mhs_ids):
    status_pool = ["lunas", "ditunda", "gagal"]
    status_weights = [0.80, 0.12, 0.08]
    nominal_pool = [2500000.00, 3500000.00, 4500000.00, 6000000.00]
    nominal_weights = [0.35, 0.35, 0.20, 0.10]
    semester_pool = [1, 2, 3, 4, 5, 6, 7, 8]
    semester_weights = [0.16, 0.15, 0.15, 0.14, 0.12, 0.10, 0.08, 0.06]

    base_dt = datetime(2024, 1, 1, 8, 0, 0)
    rows = []

    for _ in range(COUNTS["pembayaran_bpp"]):
        m_id = random.choice(mhs_ids)
        tgl_bayar = base_dt + timedelta(
            days=random.randint(0, 1050), seconds=random.randint(0, 43200)
        )
        semester = random.choices(semester_pool, weights=semester_weights, k=1)[0]
        status = random.choices(status_pool, weights=status_weights, k=1)[0]
        total_harga = random.choices(nominal_pool, weights=nominal_weights, k=1)[0]
        rows.append((tgl_bayar, semester, status, total_harga, m_id))

    sql = """
        INSERT INTO pembayaran_bpp
            (tanggal_bayar, tingkat_semester, status_pembayaran, total_harga, id_mahasiswa)
        VALUES (%s, %s, %s, %s, %s)
    """
    total, elapsed = exec_batch(cursor, conn, sql, rows)
    print(f"[pembayaran_bpp] {total} baris | {elapsed:.3f}s")


def seed_krs_mahasiswa(cursor, conn, mhs_ids, mk_ids):
    status_pool = ["disetujui", "menunggu", "ditolak"]
    status_weights = [0.75, 0.15, 0.10]
    semester_pool = [1, 2, 3, 4, 5, 6, 7, 8]
    semester_weights = [0.16, 0.15, 0.15, 0.14, 0.12, 0.10, 0.08, 0.06]

    # Beberapa MK inti & beberapa mahasiswa lebih sering muncul (distribusi tidak seragam)
    mk_weights = [3.0 if i < 60 else 1.0 for i in range(len(mk_ids))]
    mhs_weights = [2.0 if i % 7 == 0 else 1.0 for i in range(len(mhs_ids))]

    base_dt = datetime(2024, 1, 10, 7, 0, 0)
    sql = """
        INSERT INTO krs_mahasiswa
            (tanggal_submit, status_persetujuan, tingkat_semester, id_mahasiswa, id_matakuliah)
        VALUES (%s, %s, %s, %s, %s)
    """

    start_all = time.perf_counter()
    target = COUNTS["krs_mahasiswa"]
    inserted = 0

    while inserted < target:
        current_chunk = min(BATCH_SIZE, target - inserted)
        m_choices = random.choices(mhs_ids, weights=mhs_weights, k=current_chunk)
        mk_choices = random.choices(mk_ids, weights=mk_weights, k=current_chunk)
        st_choices = random.choices(
            status_pool, weights=status_weights, k=current_chunk
        )
        sem_choices = random.choices(
            semester_pool, weights=semester_weights, k=current_chunk
        )

        batch_rows = []
        for j in range(current_chunk):
            tgl_submit = base_dt + timedelta(
                days=random.randint(0, 1040), seconds=random.randint(0, 50000)
            )
            batch_rows.append(
                (tgl_submit, st_choices[j], sem_choices[j], m_choices[j], mk_choices[j])
            )

        cursor.executemany(sql, batch_rows)
        conn.commit()
        inserted += current_chunk

        if inserted % 100000 == 0 or inserted == target:
            print(f"  progress krs_mahasiswa: {inserted:,}/{target:,}")

    elapsed_all = time.perf_counter() - start_all
    print(f"[krs_mahasiswa] {inserted} baris | {elapsed_all:.3f}s")


def print_summary_and_sizes(cursor, db_name, total_elapsed):
    print("\n=== RINGKASAN JUMLAH BARIS (SELECT COUNT(*)) ===")
    table_order = [
        "fakultas",
        "prodi",
        "matakuliah",
        "dosen",
        "admin",
        "mahasiswa",
        "dosen_prodi",
        "dosen_pengampu_mk",
        "users",
        "pembayaran_bpp",
        "krs_mahasiswa",
    ]
    for tbl in table_order:
        cursor.execute(f"SELECT COUNT(*) FROM `{tbl}`")
        cnt = cursor.fetchone()[0]
        print(f"  {tbl:<20}: {cnt:,}")

    print("\n=== UKURAN TABEL (information_schema.TABLES) ===")
    cursor.execute(
        """
        SELECT
            TABLE_NAME,
            TABLE_ROWS,
            ROUND(DATA_LENGTH / 1024 / 1024, 2) AS data_mb,
            ROUND(INDEX_LENGTH / 1024 / 1024, 2) AS index_mb,
            DATA_LENGTH,
            INDEX_LENGTH
        FROM information_schema.TABLES
        WHERE TABLE_SCHEMA = %s
        ORDER BY (DATA_LENGTH + INDEX_LENGTH) DESC
        """,
        (db_name,),
    )
    for row in cursor.fetchall():
        tbl_name, est_rows, data_mb, index_mb, data_len, idx_len = row
        print(
            f"  {tbl_name:<20} | est_rows: {est_rows!s:>8} | "
            f"data: {data_mb:>6} MB ({data_len} B) | index: {index_mb:>6} MB ({idx_len} B)"
        )

    print(f"\nTotal waktu seluruh proses: {total_elapsed:.2f} detik")


def main():
    start_total = time.perf_counter()
    conn = mysql.connector.connect(**DB_CONFIG)
    cursor = conn.cursor()

    try:
        fakultas_ids = seed_fakultas(cursor, conn)
        prodi_ids = seed_prodi(cursor, conn, fakultas_ids)
        mk_ids = seed_matakuliah(cursor, conn)
        dosen_ids = seed_dosen(cursor, conn)
        admin_ids = seed_admin(cursor, conn)
        mhs_ids = seed_mahasiswa(cursor, conn, prodi_ids)
        seed_dosen_prodi(cursor, conn, dosen_ids, prodi_ids)
        seed_dosen_pengampu_mk(cursor, conn, dosen_ids, mk_ids)
        seed_users(cursor, conn, mhs_ids, dosen_ids, admin_ids)
        seed_pembayaran_bpp(cursor, conn, mhs_ids)
        seed_krs_mahasiswa(cursor, conn, mhs_ids, mk_ids)

        total_elapsed = time.perf_counter() - start_total
        print_summary_and_sizes(cursor, DB_CONFIG["database"], total_elapsed)
    except Exception:
        conn.rollback()
        raise
    finally:
        cursor.close()
        conn.close()


if __name__ == "__main__":
    main()

import argparse
import json
import math
import os
import random
import time
from collections import defaultdict
from datetime import date, datetime, timedelta

import bcrypt
import mysql.connector
from faker import Faker

# ---------------------------------------------------------------------------
# Parameter
# ---------------------------------------------------------------------------
ap = argparse.ArgumentParser()
ap.add_argument("--mhs-per-prodi", type=int, default=3700,
                help="jumlah mahasiswa per prodi (10 prodi)")
ap.add_argument("--target-detail", type=int, default=1_000_000,
                help="jumlah baris detail_krs yang diinginkan (tepat)")
ap.add_argument("--host", default=os.getenv("DB_HOST", "localhost"))
ap.add_argument("--port", type=int, default=int(os.getenv("DB_PORT", "3306")))
ap.add_argument("--user", default=os.getenv("DB_USER", "root"))
ap.add_argument("--password", default=os.getenv("DB_PASSWORD", ""))
ap.add_argument("--database", default=os.getenv("DB_NAME", "perkuliahan"))
ap.add_argument("--seed", type=int, default=2026)
args = ap.parse_args()

random.seed(args.seed)
fake = Faker("id_ID")
Faker.seed(args.seed)
t_mulai = time.time()

NULL = None


URUTAN = ["fakultas", "prodi", "periode_akademik", "admin", "dosen", "mahasiswa", "users", "matakuliah",
          "dosen_prodi", "dosen_pengampu_mk", "krs", "detail_krs", "pembayaran_bpp", "log_audit"]

conn = mysql.connector.connect(host=args.host, port=args.port, user=args.user, password=args.password,
                               database=args.database, autocommit=False)
cur = conn.cursor()
cur.execute("SELECT VERSION()")
print("Terhubung ke server:", cur.fetchone()[0])
cur.execute("SET FOREIGN_KEY_CHECKS = 0")
for _t in reversed(URUTAN):
    cur.execute(f"TRUNCATE TABLE {_t}")
cur.execute("SET FOREIGN_KEY_CHECKS = 1")
conn.commit()
waktu_insert = {}


def tulis(nama, kolom, rows, batch=5000):
    """INSERT semua baris ke tabel `nama` per batch, lalu COMMIT."""
    mulai = time.time()
    sql = f"INSERT INTO {nama} ({', '.join(kolom)}) VALUES ({', '.join(['%s'] * len(kolom))})"
    for i in range(0, len(rows), batch):
        cur.executemany(sql, rows[i:i + batch])
    conn.commit()
    waktu_insert[nama] = time.time() - mulai
    print(f"  {nama:<18} {len(rows):>10,} baris  {waktu_insert[nama]:>7.2f} detik")
    return len(rows)


def dt(d):
    return d.strftime("%Y-%m-%d %H:%M:%S")


def pilih_bobot(pilihan):
    """pilihan: list (nilai, bobot) -> satu nilai (distribusi tidak seragam)."""
    nilai, bobot = zip(*pilihan)
    return random.choices(nilai, weights=bobot, k=1)[0]


# ---------------------------------------------------------------------------
# 1. Fakultas dan prodi (5 fakultas x 2 prodi)
# ---------------------------------------------------------------------------
FAKULTAS = [
    ("Fakultas Informatika", [("S1 Informatika", "IF"), ("S1 Sistem Informasi", "SI")]),
    ("Fakultas Teknik Elektro", [("S1 Teknik Elektro", "TE"), ("S1 Teknik Telekomunikasi", "TT")]),
    ("Fakultas Rekayasa Industri", [("S1 Teknik Industri", "TI"), ("S1 Teknik Logistik", "TL")]),
    ("Fakultas Ekonomi dan Bisnis", [("S1 Manajemen", "MN"), ("S1 Akuntansi", "AK")]),
    ("Fakultas Komunikasi dan Desain", [("S1 Ilmu Komunikasi", "KO"), ("S1 Desain Komunikasi Visual", "DK")]),
]
# BPP per semester (rupiah) per prodi
BPP = {"IF": 12_500_000, "SI": 11_500_000, "TE": 12_000_000, "TT": 12_000_000, "TI": 11_000_000,
       "TL": 10_500_000, "MN": 9_500_000, "AK": 9_500_000, "KO": 9_000_000, "DK": 10_000_000}

fakultas_rows, prodi_rows, kode_prodi = [], [], {}
for i, (nf, prodis) in enumerate(FAKULTAS, start=1):
    fakultas_rows.append((i, nf))
    for np_, kode in prodis:
        pid = len(prodi_rows) + 1
        prodi_rows.append((pid, np_, i))
        kode_prodi[pid] = kode
PRODI_IDS = [p[0] for p in prodi_rows]

# ---------------------------------------------------------------------------
# 2. Mata kuliah (nama unik, relevan per prodi)
# ---------------------------------------------------------------------------
UMUM = ["Pendidikan Agama", "Pancasila", "Kewarganegaraan", "Bahasa Indonesia", "Bahasa Inggris I",
        "Bahasa Inggris II", "Kewirausahaan", "Etika Profesi", "Literasi Digital", "Kerja Praktik",
        "Metodologi Penelitian", "Tugas Akhir"]
TEKNIK = ["Kalkulus I", "Kalkulus II", "Fisika Dasar I", "Fisika Dasar II", "Aljabar Linear",
          "Statistika dan Probabilitas"]
BISNIS = ["Pengantar Ekonomi Mikro", "Pengantar Ekonomi Makro", "Pengantar Bisnis", "Matematika Ekonomi",
          "Statistika Bisnis"]
KHUSUS = {
    "IF": ["Algoritma dan Pemrograman", "Struktur Data", "Matematika Diskrit", "Organisasi dan Arsitektur Komputer",
           "Sistem Operasi", "Jaringan Komputer", "Sistem Basis Data", "Pemrograman Berorientasi Objek",
           "Desain dan Analisis Algoritma", "Rekayasa Perangkat Lunak", "Pemrograman Web", "Kecerdasan Buatan",
           "Pembelajaran Mesin", "Teori Bahasa dan Automata", "Interaksi Manusia dan Komputer", "Keamanan Informasi",
           "Komputasi Awan", "Pengolahan Citra Digital", "Sistem Terdistribusi", "Grafika Komputer"] + TEKNIK,
    "SI": ["Pengantar Sistem Informasi", "Dasar Pemrograman", "Analisis dan Perancangan Sistem Informasi",
           "Manajemen Basis Data", "Enterprise Resource Planning", "Manajemen Proyek Sistem Informasi",
           "Tata Kelola Teknologi Informasi", "Arsitektur Enterprise", "Sistem Pendukung Keputusan",
           "Analitik Data Bisnis", "E-Business", "Manajemen Risiko Teknologi Informasi", "Audit Sistem Informasi",
           "Pemrograman Aplikasi Bergerak", "Desain Pengalaman Pengguna", "Gudang Data", "Manajemen Layanan TI",
           "Sistem Informasi Akuntansi", "Matematika Diskrit", "Statistika dan Probabilitas", "Pengantar Bisnis"],
    "TE": ["Rangkaian Listrik I", "Rangkaian Listrik II", "Elektronika Analog", "Elektronika Digital",
           "Medan Elektromagnetik", "Sinyal dan Sistem", "Sistem Kendali", "Mikroprosesor dan Antarmuka",
           "Sistem Tenaga Listrik", "Mesin Listrik", "Elektronika Daya", "Instrumentasi dan Pengukuran",
           "Sistem Tertanam", "Pengolahan Sinyal Digital", "Robotika", "Energi Terbarukan",
           "Pemrograman Komputer"] + TEKNIK,
    "TT": ["Dasar Telekomunikasi", "Sistem Komunikasi Analog", "Sistem Komunikasi Digital", "Antena dan Propagasi",
           "Saluran Transmisi", "Teknik Gelombang Mikro", "Sistem Komunikasi Bergerak", "Sistem Komunikasi Optik",
           "Sistem Komunikasi Satelit", "Jaringan Telekomunikasi", "Rekayasa Trafik",
           "Teori Informasi dan Pengkodean", "Internet of Things", "Rangkaian Listrik I", "Elektronika Analog",
           "Elektronika Digital", "Sinyal dan Sistem", "Pengolahan Sinyal Digital", "Medan Elektromagnetik",
           "Pemrograman Komputer"] + TEKNIK,
    "TI": ["Pengantar Teknik Industri", "Menggambar Teknik", "Proses Manufaktur", "Penelitian Operasional I",
           "Penelitian Operasional II", "Ergonomi", "Perencanaan dan Pengendalian Produksi", "Pengendalian Kualitas",
           "Ekonomi Teknik", "Perancangan Tata Letak Fasilitas", "Analisis Perancangan Kerja", "Sistem Produksi",
           "Simulasi Sistem", "Manajemen Rantai Pasok", "Perancangan Produk", "Keselamatan dan Kesehatan Kerja",
           "Rekayasa Sistem"] + TEKNIK,
    "TL": ["Pengantar Logistik", "Manajemen Pergudangan", "Manajemen Transportasi", "Manajemen Persediaan",
           "Logistik Internasional", "Distribusi dan Jaringan Logistik", "Pengadaan dan Pembelian", "Logistik Hijau",
           "Kepabeanan dan Kepelabuhanan", "Sistem Informasi Logistik", "Perencanaan Permintaan", "Logistik Perkotaan",
           "Penelitian Operasional I", "Penelitian Operasional II", "Manajemen Rantai Pasok", "Ekonomi Teknik",
           "Simulasi Sistem", "Pengantar Bisnis"] + TEKNIK,
    "MN": ["Pengantar Manajemen", "Manajemen Pemasaran", "Manajemen Keuangan", "Manajemen Sumber Daya Manusia",
           "Manajemen Operasi", "Perilaku Organisasi", "Manajemen Strategik", "Perilaku Konsumen", "Riset Pemasaran",
           "Pemasaran Digital", "Manajemen Investasi", "Hukum Bisnis", "Bisnis Internasional", "Kepemimpinan",
           "Studi Kelayakan Bisnis", "Komunikasi Bisnis", "Pengantar Akuntansi"] + BISNIS,
    "AK": ["Pengantar Akuntansi", "Akuntansi Keuangan Menengah I", "Akuntansi Keuangan Menengah II",
           "Akuntansi Keuangan Lanjutan", "Akuntansi Biaya", "Akuntansi Manajemen", "Akuntansi Sektor Publik",
           "Auditing I", "Auditing II", "Perpajakan I", "Perpajakan II", "Sistem Informasi Akuntansi",
           "Teori Akuntansi", "Analisis Laporan Keuangan", "Akuntansi Syariah", "Akuntansi Forensik",
           "Manajemen Keuangan", "Hukum Bisnis"] + BISNIS,
    "KO": ["Pengantar Ilmu Komunikasi", "Teori Komunikasi", "Komunikasi Massa", "Komunikasi Antarpribadi",
           "Komunikasi Organisasi", "Psikologi Komunikasi", "Jurnalistik Dasar", "Hubungan Masyarakat", "Periklanan",
           "Produksi Media Audio Visual", "Metode Penelitian Komunikasi", "Komunikasi Politik",
           "Komunikasi Pemasaran Terpadu", "Media Baru dan Masyarakat", "Etika dan Hukum Media",
           "Retorika dan Public Speaking", "Manajemen Krisis Komunikasi", "Fotografi Dasar"],
    "DK": ["Nirmana Dwimatra", "Nirmana Trimatra", "Menggambar Dasar", "Tipografi", "Fotografi Dasar", "Ilustrasi",
           "Desain Grafis Digital", "Sejarah Seni Rupa dan Desain", "Desain Identitas Visual", "Desain Kemasan",
           "Animasi Dua Dimensi", "Animasi Tiga Dimensi", "Desain Antarmuka Pengguna", "Videografi",
           "Semiotika Visual", "Desain Editorial", "Portofolio Desain", "Periklanan"],
}
SKS_KHUSUS = {"Kerja Praktik": 2, "Tugas Akhir": 4, "Pendidikan Agama": 2, "Pancasila": 2, "Kewarganegaraan": 2,
              "Bahasa Indonesia": 2, "Bahasa Inggris I": 2, "Bahasa Inggris II": 2, "Etika Profesi": 2,
              "Literasi Digital": 2, "Kewirausahaan": 2}

semua_nama = []
for kode in KHUSUS:
    for n in UMUM + KHUSUS[kode]:
        if n not in semua_nama:
            semua_nama.append(n)
mk_id = {n: i for i, n in enumerate(semua_nama, start=1)}
matakuliah_rows = [(mk_id[n], n, SKS_KHUSUS.get(n, pilih_bobot([(3, 70), (4, 20), (2, 10)]))) for n in semua_nama]
assert len({r[1] for r in matakuliah_rows}) == len(matakuliah_rows), "nama matakuliah dobel"
MK_PRODI = {pid: [mk_id[n] for n in dict.fromkeys(UMUM + KHUSUS[kode_prodi[pid]])] for pid in PRODI_IDS}
MK_AKHIR = {mk_id["Tugas Akhir"], mk_id["Kerja Praktik"], mk_id["Metodologi Penelitian"]}

# ---------------------------------------------------------------------------
# 3. Periode akademik: 2019/2020 ganjil s.d. 2026/2027 ganjil (15 periode)
# ---------------------------------------------------------------------------
periode_rows, PERIODE = [], []          # PERIODE[i] = (id, tanggal_mulai)
for i in range(15):
    th = 2019 + i // 2
    if i % 2 == 0:
        mulai, selesai, sem = date(th, 8, 1), date(th + 1, 1, 31), "ganjil"
    else:
        mulai, selesai, sem = date(th + 1, 2, 1), date(th + 1, 7, 31), "genap"
    status = "aktif" if i == 14 else "nonaktif"
    periode_rows.append((i + 1, f"{th}/{th + 1}", sem, mulai, selesai, status))
    PERIODE.append((i + 1, mulai))
IDX_AKTIF = 14

# ---------------------------------------------------------------------------
# 4. Admin dan dosen
# ---------------------------------------------------------------------------
def orang(prefix_email, i):
    jk = random.choice("LP")
    nama = fake.name_male() if jk == "L" else fake.name_female()
    return jk, nama


admin_rows = []
for i in range(1, 21):
    jk, nama = orang("admin", i)
    admin_rows.append((i, f"ADM{i:03d}", nama, jk, fake.date_of_birth(minimum_age=25, maximum_age=55),
                       fake.city(), f"admin{i:03d}@kampus.ac.id"))
ADMIN_IDS = [r[0] for r in admin_rows]

dosen_rows, dosen_homebase = [], {}
did = 0
for pid in PRODI_IDS:
    for _ in range(random.randint(18, 30)):          # jumlah dosen per prodi bervariasi
        did += 1
        jk, nama = orang("dosen", did)
        kode = f"D{did:03d}"
        dosen_rows.append((did, f"{random.randint(10, 99)}{did:06d}", nama, jk, kode,
                           fake.date_of_birth(minimum_age=28, maximum_age=65), fake.city(),
                           f"{kode.lower()}@kampus.ac.id"))
        dosen_homebase[did] = pid
DOSEN_IDS = [r[0] for r in dosen_rows]

# dosen_prodi: homebase + 0..2 prodi lain di fakultas yang sama atau lain
fak_prodi = {p[0]: p[2] for p in prodi_rows}
dosen_prodi_rows, dosen_di_prodi = [], defaultdict(list)
for d in DOSEN_IDS:
    prodis = {dosen_homebase[d]}
    for _ in range(pilih_bobot([(0, 50), (1, 35), (2, 15)])):
        satu_fak = [p for p in PRODI_IDS if fak_prodi[p] == fak_prodi[dosen_homebase[d]]]
        prodis.add(random.choice(satu_fak if random.random() < 0.7 else PRODI_IDS))
    for p in sorted(prodis):
        dosen_prodi_rows.append((len(dosen_prodi_rows) + 1, d, p))
        dosen_di_prodi[p].append(d)

# ---------------------------------------------------------------------------
# 5. Mahasiswa
# ---------------------------------------------------------------------------
BOBOT_ANGKATAN = [(2019, 9), (2020, 10), (2021, 11), (2022, 12), (2023, 13), (2024, 14), (2025, 15), (2026, 16)]
LAMA_STUDI = [(8, 45), (7, 4), (9, 15), (10, 11), (11, 5), (12, 4), (13, 3), (14, 3),
              (2, 2), (3, 2), (4, 2), (5, 2), (6, 2)]            # 2..6 = berhenti studi

mahasiswa_rows, MHS = [], []          # MHS: (id, prodi, idx_mulai, idx_akhir)
mid = 0
for pid in PRODI_IDS:
    urut = defaultdict(int)
    for _ in range(args.mhs_per_prodi):
        mid += 1
        th = pilih_bobot(BOBOT_ANGKATAN)
        urut[th] += 1
        nim = f"{pid:02d}{th % 100:02d}{urut[th]:06d}"
        jk = random.choice("LP")
        depan = fake.first_name_male() if jk == "L" else fake.first_name_female()
        nama = f"{depan} {fake.last_name()}"          # mahasiswa tanpa gelar
        mulai = 2 * (th - 2019)
        akhir = min(mulai + pilih_bobot(LAMA_STUDI) - 1, IDX_AKTIF)
        ipk = 0.0 if th == 2026 else (4.0 if random.random() < 0.003 else round(min(3.99, max(1.5, random.gauss(3.2, 0.35))), 2))
        lahir = date(th - random.choice([17, 18, 18, 18, 19, 19, 20]), random.randint(1, 12), random.randint(1, 28))
        mahasiswa_rows.append((mid, nim, nama, f"{ipk:.2f}", jk, lahir, fake.city(), th,
                               f"{nim}@student.kampus.ac.id", pid))
        MHS.append((mid, pid, mulai, akhir))

# ---------------------------------------------------------------------------
# 6. KRS dan pilihan mata kuliah (sebelum kelas dibentuk)
# ---------------------------------------------------------------------------
JUMLAH_MK = [(4, 8), (5, 18), (6, 26), (7, 25), (8, 15), (9, 8)]
krs_rows = []
pilihan = []          # (id_krs, id_mahasiswa, prodi, idx_periode, id_mk, status, tgl_keputusan)
lulus = defaultdict(set)
id_krs = 0
for (m, pid, mulai, akhir) in MHS:
    for idx in range(mulai, akhir + 1):
        if idx not in (mulai, IDX_AKTIF) and random.random() < 0.04:   # cuti
            continue
        id_krs += 1
        p_id, p_mulai = PERIODE[idx]
        submit = datetime.combine(p_mulai, datetime.min.time()) + timedelta(
            days=random.randint(0, 13), hours=random.randint(7, 22), minutes=random.randint(0, 59))
        if idx == IDX_AKTIF and random.random() < 0.12:
            status_krs, tgl_submit = "draf", None
        else:
            status_krs, tgl_submit = "diajukan", submit
        krs_rows.append((id_krs, dt(tgl_submit) if tgl_submit else NULL, status_krs, m, p_id))

        semester_ke = idx - mulai + 1
        tersedia = [k for k in MK_PRODI[pid] if k not in lulus[m] and (k not in MK_AKHIR or semester_ke >= 6)]
        n = min(len(tersedia), pilih_bobot(JUMLAH_MK) if semester_ke < 8 else random.randint(1, 4))
        for k in random.sample(tersedia, n):
            if status_krs == "draf":
                st, tk = "menunggu", NULL
            elif idx == IDX_AKTIF:
                st = pilih_bobot([("menunggu", 35), ("disetujui", 57), ("ditolak", 8)])
                tk = NULL if st == "menunggu" else dt(submit + timedelta(days=random.randint(1, 10),
                                                                         hours=random.randint(0, 8)))
            else:
                st = pilih_bobot([("disetujui", 93), ("ditolak", 7)])
                tk = dt(submit + timedelta(days=random.randint(1, 10), hours=random.randint(0, 8)))
            if st == "disetujui":
                lulus[m].add(k)
            pilihan.append((id_krs, m, pid, idx, k, st, tk))

print(f"pilihan MK sebelum dipangkas: {len(pilihan):,}")
if len(pilihan) < args.target_detail:
    raise SystemExit(f"Hanya {len(pilihan):,} detail_krs dari target {args.target_detail:,}. "
                     f"Naikkan --mhs-per-prodi.")
# pangkas acak agar tepat target (hanya dari KRS yang masih punya >= 2 MK)
lebih = len(pilihan) - args.target_detail
if lebih:
    hitung = defaultdict(int)
    for p in pilihan:
        hitung[p[0]] += 1
    buang = set()
    for i in random.sample(range(len(pilihan)), len(pilihan)):
        if len(buang) == lebih:
            break
        if hitung[pilihan[i][0]] > 1:
            hitung[pilihan[i][0]] -= 1
            buang.add(i)
    pilihan = [p for i, p in enumerate(pilihan) if i not in buang]

# ---------------------------------------------------------------------------
# 7. Kelas (dosen_pengampu_mk) dibentuk dari peminat, kuota tidak pernah terlampaui
# ---------------------------------------------------------------------------
peminat = defaultdict(list)
for i, p in enumerate(pilihan):
    peminat[(p[3], p[2], p[4])].append(i)          # (periode, prodi, mk)

pengampu_rows, kelas_untuk = [], [0] * len(pilihan)
for (idx, pid, k), daftar in sorted(peminat.items()):
    random.shuffle(daftar)
    pos, nomor = 0, 0
    while pos < len(daftar):
        nomor += 1
        kuota = random.choice([30, 35, 40, 40, 45, 50])
        id_p = len(pengampu_rows) + 1
        pengampu_rows.append((id_p, random.choice(dosen_di_prodi[pid]), k, pid, PERIODE[idx][0],
                              f"{kode_prodi[pid]}-{nomor:02d}", kuota))
        for i in daftar[pos:pos + kuota]:
            kelas_untuk[i] = id_p
        pos += kuota

detail_rows = [(i + 1, p[5], p[6], p[0], kelas_untuk[i]) for i, p in enumerate(pilihan)]

# ---------------------------------------------------------------------------
# 8. Pembayaran BPP
# ---------------------------------------------------------------------------
pembayaran_rows, log_bayar = [], []
mhs_prodi = {m[0]: m[1] for m in MHS}
for (kid, _ts, status_krs, m, p_id) in krs_rows:
    idx = p_id - 1
    total = BPP[kode_prodi[mhs_prodi[m]]]
    p_mulai = PERIODE[idx][1]
    cicil = pilih_bobot([(1, 70), (2, 30)])
    for c in range(cicil):
        jumlah = total if cicil == 1 else total / 2
        tgl = datetime.combine(p_mulai, datetime.min.time()) + timedelta(
            days=random.randint(-20, 10) + c * 60, hours=random.randint(6, 23), minutes=random.randint(0, 59))
        if idx == IDX_AKTIF:
            st = pilih_bobot([("lunas", 68), ("ditunda", 22), ("gagal", 10)])
        else:
            st = pilih_bobot([("lunas", 94), ("gagal", 6)])
        pembayaran_rows.append((len(pembayaran_rows) + 1, dt(tgl), st, f"{jumlah:.2f}", m, p_id))
        if st == "gagal":                          # dibayar ulang dan lunas (kecuali periode aktif)
            if idx != IDX_AKTIF:
                pembayaran_rows.append((len(pembayaran_rows) + 1, dt(tgl + timedelta(days=random.randint(1, 7))),
                                        "lunas", f"{jumlah:.2f}", m, p_id))

# ---------------------------------------------------------------------------
# 9. Users (admin, dosen, mahasiswa)
# ---------------------------------------------------------------------------
# Satu hash bcrypt dipakai bersama untuk password uji "sandi123" (hashing 30 ribu kali terlalu lama).
HASH = bcrypt.hashpw(b"sandi123", bcrypt.gensalt(rounds=10)).decode()
users_rows, user_admin = [], {}
for a in ADMIN_IDS:
    uid = len(users_rows) + 1
    users_rows.append((uid, f"admin{a:03d}", HASH, "admin", NULL, NULL, a))
    user_admin[a] = uid
for d in dosen_rows:
    users_rows.append((len(users_rows) + 1, d[4].lower(), HASH, "dosen", NULL, d[0], NULL))
for r in mahasiswa_rows:
    # mahasiswa baru angkatan 2026: sebagian belum membuat password (masih NULL)
    pw = NULL if r[7] == 2026 and random.random() < 0.15 else HASH
    users_rows.append((len(users_rows) + 1, r[1], pw, "mahasiswa", r[0], NULL, NULL))

# ---------------------------------------------------------------------------
# 10. Log audit: keputusan KRS periode aktif + verifikasi pembayaran 2 periode terakhir
# ---------------------------------------------------------------------------
log_rows = []
for (id_d, st, tk, id_k, _p) in detail_rows:
    if tk != NULL and st != "menunggu" and krs_rows[id_k - 1][4] == IDX_AKTIF + 1:
        log_rows.append((len(log_rows) + 1, "detail_krs", "UPDATE", tk,
                         json.dumps({"id_detail": id_d, "status_persetujuan": "menunggu"}),
                         json.dumps({"id_detail": id_d, "status_persetujuan": st}),
                         user_admin[random.choice(ADMIN_IDS)]))
for (id_b, tgl, st, _j, _m, p_id) in pembayaran_rows:
    if p_id >= IDX_AKTIF and st != "ditunda":
        waktu = dt(datetime.strptime(tgl, "%Y-%m-%d %H:%M:%S") + timedelta(hours=random.randint(1, 48)))
        log_rows.append((len(log_rows) + 1, "pembayaran_bpp", "UPDATE", waktu,
                         json.dumps({"id_bayar": id_b, "status_pembayaran": "ditunda"}),
                         json.dumps({"id_bayar": id_b, "status_pembayaran": st}),
                         user_admin[random.choice(ADMIN_IDS)]))
log_rows.sort(key=lambda r: r[3])
log_rows = [(i + 1,) + r[1:] for i, r in enumerate(log_rows)]

# ---------------------------------------------------------------------------
# Tulis CSV (urutan sesuai foreign key)
# ---------------------------------------------------------------------------
t_buat = time.time() - t_mulai
print(f"Data dibuat di memori dalam {t_buat:.1f} detik. Memasukkan ke database:")
tulis("fakultas", ["id_fakultas", "nama_fakultas"], fakultas_rows)
tulis("prodi", ["id_prodi", "nama_prodi", "id_fakultas"], prodi_rows)
tulis("periode_akademik", ["id_periode", "tahun_akademik", "semester", "tanggal_mulai", "tanggal_selesai",
                           "status_periode"], periode_rows)
tulis("admin", ["id_admin", "kode_admin", "nama_lengkap", "jenis_kelamin", "tanggal_lahir", "kota_asal",
                "email"], admin_rows)
tulis("dosen", ["id_dosen", "nid", "nama_lengkap", "jenis_kelamin", "kode_dosen", "tanggal_lahir",
                "kota_asal", "email"], dosen_rows)
tulis("mahasiswa", ["id_mahasiswa", "nim", "nama_lengkap", "ipk", "jenis_kelamin", "tanggal_lahir",
                    "kota_asal", "tahun_masuk", "email", "id_prodi"], mahasiswa_rows)
tulis("users", ["id_user", "username", "password", "role", "id_mahasiswa", "id_dosen", "id_admin"], users_rows)
tulis("matakuliah", ["id_matakuliah", "nama_matakuliah", "jumlah_sks"], matakuliah_rows)
tulis("dosen_prodi", ["id_dp", "id_dosen", "id_prodi"], dosen_prodi_rows)
tulis("dosen_pengampu_mk", ["id_pengampu", "id_dosen", "id_matakuliah", "id_prodi", "id_periode", "kode_kls",
                            "kuota"], pengampu_rows)
tulis("krs", ["id_krs", "tanggal_submit", "status_pengajuan", "id_mahasiswa", "id_periode"], krs_rows)
tulis("detail_krs", ["id_detail", "status_persetujuan", "tanggal_keputusan", "id_krs", "id_pengampu"],
      detail_rows)
tulis("pembayaran_bpp", ["id_bayar", "tanggal_bayar", "status_pembayaran", "total_harga", "id_mahasiswa",
                         "id_periode"], pembayaran_rows)
tulis("log_audit", ["id_log", "nama_tabel", "aksi", "tanggal_aktivitas", "data_sebelum", "data_sesudah",
                    "id_user"], log_rows)
print(f"  {'TOTAL INSERT':<18} {'':>10}        {sum(waktu_insert.values()):>7.2f} detik")

# --- Bukti: jumlah baris -------------------------------------------------
print(f"\n{'tabel':<20}{'COUNT(*)':>12}")
for t in URUTAN:
    cur.execute(f"SELECT COUNT(*) FROM {t}")
    print(f"{t:<20}{cur.fetchone()[0]:>12,}")

# --- Bukti: tidak ada baris yatim -----------------------------------------
CEK_YATIM = [
    ("prodi.id_fakultas", "SELECT COUNT(*) FROM prodi c LEFT JOIN fakultas p ON p.id_fakultas=c.id_fakultas WHERE p.id_fakultas IS NULL"),
    ("mahasiswa.id_prodi", "SELECT COUNT(*) FROM mahasiswa c LEFT JOIN prodi p ON p.id_prodi=c.id_prodi WHERE p.id_prodi IS NULL"),
    ("krs.id_mahasiswa", "SELECT COUNT(*) FROM krs c LEFT JOIN mahasiswa p ON p.id_mahasiswa=c.id_mahasiswa WHERE p.id_mahasiswa IS NULL"),
    ("detail_krs.id_krs", "SELECT COUNT(*) FROM detail_krs c LEFT JOIN krs p ON p.id_krs=c.id_krs WHERE p.id_krs IS NULL"),
    ("detail_krs.id_pengampu", "SELECT COUNT(*) FROM detail_krs c LEFT JOIN dosen_pengampu_mk p ON p.id_pengampu=c.id_pengampu WHERE p.id_pengampu IS NULL"),
    ("pembayaran_bpp.id_mahasiswa", "SELECT COUNT(*) FROM pembayaran_bpp c LEFT JOIN mahasiswa p ON p.id_mahasiswa=c.id_mahasiswa WHERE p.id_mahasiswa IS NULL"),
    ("dosen_pengampu_mk.id_dosen", "SELECT COUNT(*) FROM dosen_pengampu_mk c LEFT JOIN dosen p ON p.id_dosen=c.id_dosen WHERE p.id_dosen IS NULL"),
    ("log_audit.id_user", "SELECT COUNT(*) FROM log_audit c LEFT JOIN users p ON p.id_user=c.id_user WHERE c.id_user IS NOT NULL AND p.id_user IS NULL"),
]
print("\nCek baris yatim (harus 0):")
for nama, q in CEK_YATIM:
    cur.execute(q)
    print(f"  {nama:<30}{cur.fetchone()[0]}")

# --- Bukti konsistensi: tidak ada kelas melebihi kuota -----------------------
cur.execute("""SELECT COUNT(*) FROM (SELECT p.id_pengampu FROM dosen_pengampu_mk p
               JOIN detail_krs d ON d.id_pengampu = p.id_pengampu
               GROUP BY p.id_pengampu, p.kuota HAVING COUNT(*) > p.kuota) x""")
print(f"  {'kelas melebihi kuota':<30}{cur.fetchone()[0]}")

# --- Bukti: ukuran tabel ---------------------------------------------------
cur.execute("ANALYZE TABLE " + ", ".join(URUTAN))
cur.fetchall()
cur.execute("""SELECT table_name, table_rows, ROUND(data_length/1024/1024, 2), ROUND(index_length/1024/1024, 2)
               FROM information_schema.TABLES WHERE table_schema = DATABASE() ORDER BY data_length DESC""")
print(f"\n{'tabel':<20}{'table_rows*':>12}{'data (MB)':>11}{'index (MB)':>12}")
for t, rows, d, i in cur.fetchall():
    print(f"{t:<20}{rows:>12,}{d:>11}{i:>12}")
print("* table_rows di InnoDB adalah perkiraan; pakai COUNT(*) di atas untuk angka pasti.")
print(f"\nSelesai seluruhnya dalam {time.time() - t_mulai:.1f} detik")
conn.close()

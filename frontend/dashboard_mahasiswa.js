const API_BASE = "http://localhost:8080";
const sessionRaw = localStorage.getItem("kampus_session");
const session = sessionRaw ? JSON.parse(sessionRaw) : null;

// ===== Sesi login berbasis token =====
// Token didapat saat login dan dikirim di setiap request lewat header Authorization.
// Jika token tidak ada / kedaluwarsa (server membalas 401), user diarahkan ke halaman login.
if (session && !session.token) {
  localStorage.removeItem("kampus_session");
  window.location.href = "login.html";
}
const fetchAsli = window.fetch.bind(window);
window.fetch = async (...args) => {
  const res = await fetchAsli(...args);
  if (res.status === 401) {
    localStorage.removeItem("kampus_session");
    alert("Sesi login berakhir atau tidak sah. Silakan login ulang.");
    window.location.href = "login.html";
  }
  return res;
};

if (!session || session.role !== "mahasiswa" || !session.id_mahasiswa) {
  window.location.href = "login.html";
}

const mhsId = session.id_mahasiswa;
let krsPage = 1;
const krsLimit = 10;

document.getElementById("userInfo").textContent =
  `Login sebagai: ${session.username} | Role: ${session.role}`;

document.getElementById("logoutBtn").addEventListener("click", () => {
  localStorage.removeItem("kampus_session");
  window.location.href = "login.html";
});

function showDashAlert(type, msg) {
  const el = document.getElementById("dashAlert");
  el.className = `alert show ${type}`;
  el.textContent = msg;
}

// Mengubah "2026-02-05T16:46:06+07:00" menjadi "5 Feb 2026, 16.46"
function formatTanggal(iso) {
  if (!iso) return "-";
  const d = new Date(iso);
  if (isNaN(d)) return iso;
  return d.toLocaleString("id-ID", {
    day: "numeric",
    month: "short",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });
}

function authHeaders(extra = {}) {
  return {
    "Content-Type": "application/json",
    Authorization: `Bearer ${session.token}`,
    ...extra,
  };
}

// Navigasi tab
document.querySelectorAll(".nav-btn").forEach((btn) => {
  btn.addEventListener("click", () => {
    document.querySelectorAll(".nav-btn").forEach((b) => b.classList.remove("active"));
    btn.classList.add("active");
    const target = btn.dataset.tab;
    ["krs", "bpp", "laporan"].forEach((tab) => {
      document.getElementById(`tab-${tab}`).classList.toggle("hidden", tab !== target);
    });
    if (target === "krs") {
      loadMatakuliah();
      loadKrs();
    } else if (target === "bpp") {
      loadBpp();
    } else if (target === "laporan") {
      loadLaporanLunas();
    }
  });
});

async function loadMatakuliah() {
  const q = encodeURIComponent(document.getElementById("mkSearch").value.trim());
  const url = `${API_BASE}/api/mahasiswa/matakuliah?page=1&limit=20&q=${q}`;

  try {
    const res = await fetch(url, { headers: authHeaders() });
    const json = await res.json();
    if (!res.ok) {
      showDashAlert("error", json.error || "Gagal memuat daftar mata kuliah.");
      return;
    }
    const tbody = document.getElementById("mkTableBody");
    tbody.innerHTML = "";
    const rows = json.data || [];
    if (!rows.length) {
      tbody.innerHTML = `<tr><td colspan="4">Tidak ada mata kuliah.</td></tr>`;
      return;
    }
    rows.forEach((mk, i) => {
      const idMk = mk.id_matakuliah; // dipakai di belakang layar, tidak ditampilkan
      const namaMk = mk.nama_matakuliah || "-";
      const sks = mk.jumlah_sks ?? "-";
      const tr = document.createElement("tr");
      tr.innerHTML = `
        <td>${i + 1}</td>
        <td>${namaMk}</td>
        <td>${sks}</td>
        <td><button type="button" class="btn-sm primary">+ Tambah</button></td>
      `;
      tr.querySelector("button").addEventListener("click", () => tambahKeKeranjang(idMk, namaMk, Number(sks) || 0));
      tbody.appendChild(tr);
    });
  } catch {
    showDashAlert("error", "Gagal memuat daftar mata kuliah.");
  }
}

// ===== Keranjang KRS =====
// Mata kuliah yang dipilih ditampung dulu di sini, lalu dikirim sekaligus saat Submit KRS.
const MAKS_MK = 10;
const MAKS_SKS = 24;
let keranjang = []; // isi: { id, nama, sks }  (id disimpan tersembunyi, tidak ditampilkan)

function renderKeranjang() {
  const tbody = document.getElementById("keranjangBody");
  tbody.innerHTML = "";
  const totalSks = keranjang.reduce((jml, mk) => jml + mk.sks, 0);
  const elSks = document.getElementById("keranjangSks");
  elSks.textContent = totalSks;
  elSks.style.color = totalSks > MAKS_SKS ? "#b91c1c" : "";

  if (!keranjang.length) {
    tbody.innerHTML = `<tr><td colspan="4">Keranjang masih kosong.</td></tr>`;
    return;
  }
  keranjang.forEach((mk, i) => {
    const tr = document.createElement("tr");
    tr.innerHTML = `
      <td>${i + 1}</td>
      <td></td>
      <td>${mk.sks}</td>
      <td><button type="button" class="btn-sm danger">Hapus</button></td>
    `;
    tr.children[1].textContent = mk.nama;
    tr.querySelector("button").addEventListener("click", () => {
      keranjang = keranjang.filter((x) => x.id !== mk.id);
      renderKeranjang();
    });
    tbody.appendChild(tr);
  });
}

function tambahKeKeranjang(idMk, namaMk, sks) {
  if (keranjang.some((x) => x.id === idMk)) {
    showDashAlert("error", `"${namaMk}" sudah ada di keranjang.`);
    return;
  }
  if (keranjang.length >= MAKS_MK) {
    showDashAlert("error", `Maksimal ${MAKS_MK} mata kuliah sekali submit.`);
    return;
  }
  keranjang.push({ id: idMk, nama: namaMk, sks });
  renderKeranjang();
  const total = keranjang.reduce((jml, mk) => jml + mk.sks, 0);
  if (total > MAKS_SKS) {
    showDashAlert("error", `Total SKS di keranjang ${total}, melebihi batas ${MAKS_SKS} SKS.`);
  } else {
    showDashAlert("success", `"${namaMk}" ditambahkan ke keranjang.`);
  }
}

document.getElementById("btnLoadMk").addEventListener("click", loadMatakuliah);

document.getElementById("krsSubmitForm").addEventListener("submit", async (e) => {
  e.preventDefault();
  if (!keranjang.length) {
    showDashAlert("error", "Keranjang masih kosong. Tambahkan mata kuliah dari daftar di bawah.");
    return;
  }
  const semester = Number(document.getElementById("krsSemester").value);
  if (!semester || semester < 1 || semester > 14) {
    showDashAlert("error", "Tingkat semester harus antara 1 sampai 14.");
    return;
  }
  const totalSks = keranjang.reduce((jml, mk) => jml + mk.sks, 0);
  if (!confirm(`Submit ${keranjang.length} mata kuliah (${totalSks} SKS) untuk semester ${semester}?`)) {
    return;
  }

  // Semua mata kuliah dikirim sekaligus -> diproses backend dalam SATU transaksi
  const payload = {
    tingkat_semester: semester,
    id_matakuliah: keranjang.map((mk) => mk.id),
  };
  const btn = document.getElementById("btnSubmitKrs");
  btn.disabled = true;
  try {
    const res = await fetch(`${API_BASE}/api/mahasiswa/krs/submit`, {
      method: "POST",
      headers: authHeaders(),
      body: JSON.stringify(payload),
    });
    const data = await res.json();
    if (!res.ok) {
      showDashAlert("error", data.error || "Gagal submit KRS.");
      return;
    }
    showDashAlert("success", data.message || "KRS berhasil diajukan.");
    keranjang = [];
    renderKeranjang();
    e.target.reset();
    krsPage = 1;
    loadKrs();
  } catch {
    showDashAlert("error", "Gagal menghubungi server.");
  } finally {
    btn.disabled = false;
  }
});

async function loadKrs() {
  const status = encodeURIComponent(document.getElementById("krsStatusFilter").value);
  const url = `${API_BASE}/api/mahasiswa/${mhsId}/krs?page=${krsPage}&limit=${krsLimit}&status=${status}`;

  try {
    const res = await fetch(url, { headers: authHeaders() });
    const json = await res.json();
    if (!res.ok) {
      showDashAlert("error", json.error || "Gagal memuat data KRS.");
      return;
    }
    const tbody = document.getElementById("krsTableBody");
    tbody.innerHTML = "";
    const rows = json.data || [];
    if (!rows.length) {
      tbody.innerHTML = `<tr><td colspan="6">Belum ada data KRS.</td></tr>`;
    } else {
      rows.forEach((item, i) => {
        const namaMk = item.nama_matakuliah || `MK #${item.id_matakuliah}`;
        const sks = item.jumlah_sks ?? "-";
        const sem = item.tingkat_semester ?? "-";
        const canEdit = item.status_persetujuan === "menunggu";
        const tr = document.createElement("tr");
        tr.innerHTML = `
          <td>${(krsPage - 1) * krsLimit + i + 1}</td>
          <td>${namaMk}</td>
          <td>${sks}</td>
          <td>${sem}</td>
          <td>${item.status_persetujuan}</td>
          <td>
            ${
              canEdit
                ? `<button type="button" class="btn-sm danger" onclick="batalKrs(${item.id_krs})">Batalkan</button>`
                : `<span class="meta">Terkunci</span>`
            }
          </td>
        `;
        tbody.appendChild(tr);
      });
    }
    document.getElementById("krsPageInfo").textContent =
      `Halaman ${json.page || krsPage} (Total: ${json.total ?? 0})`;
  } catch {
    showDashAlert("error", "Gagal memuat data KRS.");
  }
}

window.batalKrs = async function (idKrs) {
  try {
    const res = await fetch(
      `${API_BASE}/api/mahasiswa/krs/${idKrs}?id_mahasiswa=${mhsId}`,
      { method: "DELETE", headers: authHeaders() }
    );
    const data = await res.json();
    if (!res.ok) {
      showDashAlert("error", data.error || "Gagal membatalkan KRS.");
      return;
    }
    showDashAlert("success", data.message || "KRS dibatalkan.");
    loadKrs();
  } catch {
    showDashAlert("error", "Gagal menghubungi server.");
  }
};

document.getElementById("btnLoadKrs").addEventListener("click", () => {
  krsPage = 1;
  loadKrs();
});
document.getElementById("krsPrev").addEventListener("click", () => {
  if (krsPage > 1) {
    krsPage--;
    loadKrs();
  }
});
document.getElementById("krsNext").addEventListener("click", () => {
  krsPage++;
  loadKrs();
});

document.getElementById("bppForm").addEventListener("submit", async (e) => {
  e.preventDefault();
  const payload = {
    id_mahasiswa: Number(mhsId),
    tingkat_semester: Number(document.getElementById("bppSemester").value),
    total_harga: Number(document.getElementById("bppJumlah").value),
  };
  try {
    const res = await fetch(`${API_BASE}/api/mahasiswa/bpp`, {
      method: "POST",
      headers: authHeaders(),
      body: JSON.stringify(payload),
    });
    const data = await res.json();
    if (!res.ok) {
      showDashAlert("error", data.error || "Gagal mencatat pembayaran BPP.");
      return;
    }
    showDashAlert("success", data.message || "Pembayaran BPP tercatat.");
    e.target.reset();
    loadBpp();
  } catch {
    showDashAlert("error", "Gagal menghubungi server.");
  }
});

async function loadBpp() {
  try {
    const res = await fetch(`${API_BASE}/api/mahasiswa/${mhsId}/bpp?page=1&limit=20`, {
      headers: authHeaders(),
    });
    const json = await res.json();
    if (!res.ok) {
      showDashAlert("error", json.error || "Gagal memuat riwayat BPP.");
      return;
    }
    const tbody = document.getElementById("bppTableBody");
    tbody.innerHTML = "";
    const rows = json.data || [];
    if (!rows.length) {
      tbody.innerHTML = `<tr><td colspan="5">Belum ada riwayat BPP.</td></tr>`;
      return;
    }
    rows.forEach((b, i) => {
      const nominal = b.total_harga ?? 0;
      const tr = document.createElement("tr");
      tr.innerHTML = `
        <td>${i + 1}</td>
        <td>${b.tingkat_semester}</td>
        <td>Rp ${Number(nominal).toLocaleString("id-ID")}</td>
        <td>${b.status_pembayaran}</td>
        <td>${formatTanggal(b.tanggal_bayar)}</td>
      `;
      tbody.appendChild(tr);
    });
  } catch {
    showDashAlert("error", "Gagal memuat riwayat BPP.");
  }
}

async function loadLaporanLunas() {
  const bulan = encodeURIComponent(document.getElementById("lapBulan").value.trim());
  try {
    const res = await fetch(
      `${API_BASE}/api/mahasiswa/${mhsId}/laporan/bpp-lunas?page=1&limit=20&bulan=${bulan}`,
      { headers: authHeaders() }
    );
    const json = await res.json();
    if (!res.ok) {
      showDashAlert("error", json.error || "Gagal memuat laporan BPP lunas.");
      return;
    }

    document.getElementById("lapTotalCount").textContent = json.total ?? 0;
    document.getElementById("lapTotalNominal").textContent =
      `Rp ${Number(json.grand_total_nominal || 0).toLocaleString("id-ID")}`;

    const bulanBody = document.getElementById("lapBulanBody");
    bulanBody.innerHTML = "";
    const ringkasan = json.ringkasan_per_bulan || [];
    if (!ringkasan.length) {
      bulanBody.innerHTML = `<tr><td colspan="3">Belum ada rekap per bulan.</td></tr>`;
    } else {
      ringkasan.forEach((r) => {
        bulanBody.innerHTML += `
          <tr>
            <td>${r.bulan}</td>
            <td>${r.jumlah_transaksi}</td>
            <td>Rp ${Number(r.total_nominal).toLocaleString("id-ID")}</td>
          </tr>
        `;
      });
    }

    const detailBody = document.getElementById("lapDetailBody");
    detailBody.innerHTML = "";
    const items = json.data || [];
    if (!items.length) {
      detailBody.innerHTML = `<tr><td colspan="5">Tidak ada pembayaran berstatus lunas.</td></tr>`;
    } else {
      items.forEach((d, i) => {
        detailBody.innerHTML += `
          <tr>
            <td>${i + 1}</td>
            <td>${d.tingkat_semester}</td>
            <td>Rp ${Number(d.total_harga).toLocaleString("id-ID")}</td>
            <td>${d.status_pembayaran}</td>
            <td>${formatTanggal(d.tanggal_bayar)}</td>
          </tr>
        `;
      });
    }
  } catch {
    showDashAlert("error", "Gagal memuat laporan BPP lunas.");
  }
}

loadMatakuliah();
loadKrs();
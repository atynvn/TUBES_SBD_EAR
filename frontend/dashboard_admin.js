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

if (!session || session.role !== "admin") {
  window.location.href = "login.html";
}

let adminKrsPage = 1;
let adminBppPage = 1;
let tunggakPage = 1;
const pageLimit = 10;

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

function authHeaders() {
  return {
    "Content-Type": "application/json",
    Authorization: `Bearer ${session.token}`,
  };
}

document.querySelectorAll(".nav-btn").forEach((btn) => {
  btn.addEventListener("click", () => {
    document.querySelectorAll(".nav-btn").forEach((b) => b.classList.remove("active"));
    btn.classList.add("active");
    const target = btn.dataset.tab;
    ["akun", "krs", "bpp", "laporan"].forEach((tab) => {
      document.getElementById(`tab-${tab}`).classList.toggle("hidden", tab !== target);
    });
    if (target === "krs") {
      loadAdminKrs();
    } else if (target === "bpp") {
      loadAdminBpp();
    } else if (target === "laporan") {
      loadLaporanTunggak();
    }
  });
});

// 1. Buat akun oleh admin
document.getElementById("createUserForm").addEventListener("submit", async (e) => {
  e.preventDefault();
  const username = document.getElementById("newUsername").value.trim();
  const role = document.getElementById("newRole").value;
  const nomorInduk = document.getElementById("newNomorInduk").value.trim();

  // Admin cukup mengisi NIM / NID / Kode Admin; backend yang mencari datanya
  const payload = {
    username,
    role,
    nomor_induk: nomorInduk,
  };

  try {
    const res = await fetch(`${API_BASE}/api/admin/users`, {
      method: "POST",
      headers: authHeaders(),
      body: JSON.stringify(payload),
    });
    const data = await res.json();
    if (!res.ok) {
      showDashAlert("error", data.error || "Gagal membuat akun pengguna.");
      return;
    }
    showDashAlert(
      "success",
      data.message || `Akun '${username}' berhasil dibuat. Pemilik akun bisa membuat password lewat menu Aktivasi Akun.`
    );
    e.target.reset();
    document.getElementById("labelNomorInduk").textContent = "NIM Mahasiswa";
  } catch {
    showDashAlert("error", "Gagal menghubungi server.");
  }
});

// 1b. Reset password akun (password dikosongkan, user aktivasi ulang)
document.getElementById("resetPasswordForm").addEventListener("submit", async (e) => {
  e.preventDefault();
  const username = document.getElementById("resetUsername").value.trim();
  if (!confirm(`Reset password akun "${username}"? Pemilik akun harus aktivasi ulang.`)) {
    return;
  }
  try {
    const res = await fetch(`${API_BASE}/api/admin/users/reset-password`, {
      method: "PATCH",
      headers: authHeaders(),
      body: JSON.stringify({ username }),
    });
    const data = await res.json();
    if (!res.ok) {
      showDashAlert("error", data.error || "Gagal me-reset password.");
      return;
    }
    showDashAlert("success", data.message || "Password berhasil di-reset.");
    e.target.reset();
  } catch {
    showDashAlert("error", "Gagal menghubungi server.");
  }
});

// Label nomor induk berubah mengikuti role yang dipilih
const labelNomorInduk = {
  mahasiswa: "NIM Mahasiswa",
  dosen: "NID Dosen",
  admin: "Kode Admin",
};
document.getElementById("newRole").addEventListener("change", (e) => {
  document.getElementById("labelNomorInduk").textContent = labelNomorInduk[e.target.value];
});

// 2. Persetujuan KRS
async function loadAdminKrs() {
  const status = encodeURIComponent(document.getElementById("adminKrsStatus").value);
  const cari = encodeURIComponent(document.getElementById("adminKrsCari").value.trim());
  const url = `${API_BASE}/api/admin/krs?page=${adminKrsPage}&limit=${pageLimit}&status=${status}&q=${cari}`;

  try {
    const res = await fetch(url, { headers: authHeaders() });
    const json = await res.json();
    if (!res.ok) {
      showDashAlert("error", json.error || "Gagal memuat data KRS.");
      return;
    }

    const tbody = document.getElementById("adminKrsBody");
    tbody.innerHTML = "";
    const rows = json.data || [];
    if (!rows.length) {
      tbody.innerHTML = `<tr><td colspan="7">Tidak ada data KRS.</td></tr>`;
    } else {
      rows.forEach((k, i) => {
        const namaMhs = k.nama_mahasiswa || "-";
        const namaMk = k.nama_matakuliah || "-";
        const sem = k.tingkat_semester ?? "-";
        tbody.innerHTML += `
          <tr>
            <td>${(adminKrsPage - 1) * pageLimit + i + 1}</td>
            <td>${namaMhs}</td>
            <td>${k.nim || "-"}</td>
            <td>${namaMk}</td>
            <td>${sem}</td>
            <td>${k.status_persetujuan}</td>
            <td>
              <div class="action-cell">
                <select id="krs-status-${k.id_krs}" class="inline-select">
                  <option value="menunggu" ${k.status_persetujuan === "menunggu" ? "selected" : ""}>menunggu</option>
                  <option value="disetujui" ${k.status_persetujuan === "disetujui" ? "selected" : ""}>disetujui</option>
                  <option value="ditolak" ${k.status_persetujuan === "ditolak" ? "selected" : ""}>ditolak</option>
                </select>
                <button type="button" class="btn-sm primary" onclick="updateKrsStatus(${k.id_krs})">Simpan</button>
              </div>
            </td>
          </tr>
        `;
      });
    }
    document.getElementById("adminKrsPageInfo").textContent =
      `Halaman ${json.page || adminKrsPage} (Total: ${json.total ?? 0})`;
  } catch {
    showDashAlert("error", "Gagal memuat data KRS.");
  }
}

window.updateKrsStatus = async function (idKrs) {
  const statusBaru = document.getElementById(`krs-status-${idKrs}`).value;
  try {
    const res = await fetch(`${API_BASE}/api/admin/krs/${idKrs}/status`, {
      method: "PATCH",
      headers: authHeaders(),
      body: JSON.stringify({ status_persetujuan: statusBaru }),
    });
    const data = await res.json();
    if (!res.ok) {
      showDashAlert("error", data.error || "Gagal memperbarui status KRS.");
      return;
    }
    showDashAlert("success", data.message || `Status KRS diubah menjadi '${statusBaru}'.`);
    loadAdminKrs();
  } catch {
    showDashAlert("error", "Gagal menghubungi server.");
  }
};

document.getElementById("btnLoadAdminKrs").addEventListener("click", () => {
  adminKrsPage = 1;
  loadAdminKrs();
});
document.getElementById("adminKrsPrev").addEventListener("click", () => {
  if (adminKrsPage > 1) {
    adminKrsPage--;
    loadAdminKrs();
  }
});
document.getElementById("adminKrsNext").addEventListener("click", () => {
  adminKrsPage++;
  loadAdminKrs();
});

// 3. Status Pembayaran BPP
async function loadAdminBpp() {
  const status = encodeURIComponent(document.getElementById("adminBppStatus").value);
  const cari = encodeURIComponent(document.getElementById("adminBppCari").value.trim());
  const url = `${API_BASE}/api/admin/bpp?page=${adminBppPage}&limit=${pageLimit}&status=${status}&q=${cari}`;

  try {
    const res = await fetch(url, { headers: authHeaders() });
    const json = await res.json();
    if (!res.ok) {
      showDashAlert("error", json.error || "Gagal memuat data pembayaran BPP.");
      return;
    }

    const tbody = document.getElementById("adminBppBody");
    tbody.innerHTML = "";
    const rows = json.data || [];
    if (!rows.length) {
      tbody.innerHTML = `<tr><td colspan="7">Tidak ada data pembayaran BPP.</td></tr>`;
    } else {
      rows.forEach((b, i) => {
        const idBayar = b.id_bayar; // dipakai di belakang layar, tidak ditampilkan
        const namaMhs = b.nama_mahasiswa || "-";
        const nominal = b.total_harga ?? 0;
        tbody.innerHTML += `
          <tr>
            <td>${(adminBppPage - 1) * pageLimit + i + 1}</td>
            <td>${namaMhs}</td>
            <td>${b.nim || "-"}</td>
            <td>${b.tingkat_semester}</td>
            <td>Rp ${Number(nominal).toLocaleString("id-ID")}</td>
            <td>${b.status_pembayaran}</td>
            <td>
              <div class="action-cell">
                <select id="bpp-status-${idBayar}" class="inline-select">
                  <option value="lunas" ${b.status_pembayaran === "lunas" ? "selected" : ""}>lunas</option>
                  <option value="ditunda" ${b.status_pembayaran === "ditunda" ? "selected" : ""}>ditunda</option>
                  <option value="gagal" ${b.status_pembayaran === "gagal" ? "selected" : ""}>gagal</option>
                </select>
                <button type="button" class="btn-sm primary" onclick="updateBppStatus(${idBayar})">Simpan</button>
              </div>
            </td>
          </tr>
        `;
      });
    }
    document.getElementById("adminBppPageInfo").textContent =
      `Halaman ${json.page || adminBppPage} (Total: ${json.total ?? 0})`;
  } catch {
    showDashAlert("error", "Gagal memuat data pembayaran BPP.");
  }
}

window.updateBppStatus = async function (idBayar) {
  const statusBaru = document.getElementById(`bpp-status-${idBayar}`).value;
  try {
    const res = await fetch(`${API_BASE}/api/admin/bpp/${idBayar}/status`, {
      method: "PATCH",
      headers: authHeaders(),
      body: JSON.stringify({ status_pembayaran: statusBaru }),
    });
    const data = await res.json();
    if (!res.ok) {
      showDashAlert("error", data.error || "Gagal memperbarui status pembayaran BPP.");
      return;
    }
    showDashAlert("success", data.message || `Status BPP diubah menjadi '${statusBaru}'.`);
    loadAdminBpp();
  } catch {
    showDashAlert("error", "Gagal menghubungi server.");
  }
};

document.getElementById("btnLoadAdminBpp").addEventListener("click", () => {
  adminBppPage = 1;
  loadAdminBpp();
});
document.getElementById("adminBppPrev").addEventListener("click", () => {
  if (adminBppPage > 1) {
    adminBppPage--;
    loadAdminBpp();
  }
});
document.getElementById("adminBppNext").addEventListener("click", () => {
  adminBppPage++;
  loadAdminBpp();
});

// 4. Laporan Agregasi BPP Ditunda & Gagal
async function loadLaporanTunggak() {
  const status = encodeURIComponent(document.getElementById("tunggakStatus").value);
  const bulan = encodeURIComponent(document.getElementById("tunggakBulan").value.trim());
  const url = `${API_BASE}/api/admin/laporan/bpp-tertunggak?page=${tunggakPage}&limit=${pageLimit}&status=${status}&bulan=${bulan}`;

  try {
    const res = await fetch(url, { headers: authHeaders() });
    const json = await res.json();
    if (!res.ok) {
      showDashAlert("error", json.error || "Gagal memuat laporan BPP ditunda & gagal.");
      return;
    }

    document.getElementById("tunggakTotalCount").textContent = json.total ?? 0;
    document.getElementById("tunggakTotalNominal").textContent =
      `Rp ${Number(json.grand_total_nominal || 0).toLocaleString("id-ID")}`;

    const bulanBody = document.getElementById("tunggakBulanBody");
    bulanBody.innerHTML = "";
    const ringkasan = json.ringkasan_per_bulan || [];
    if (!ringkasan.length) {
      bulanBody.innerHTML = `<tr><td colspan="3">Tidak ada rekap per bulan.</td></tr>`;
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

    const detailBody = document.getElementById("tunggakDetailBody");
    detailBody.innerHTML = "";
    const items = json.data || [];
    if (!items.length) {
      detailBody.innerHTML = `<tr><td colspan="7">Tidak ada pembayaran berstatus ditunda atau gagal.</td></tr>`;
    } else {
      items.forEach((d, i) => {
        const namaMhs = d.nama_lengkap || "-";
        detailBody.innerHTML += `
          <tr>
            <td>${(tunggakPage - 1) * pageLimit + i + 1}</td>
            <td>${namaMhs}</td>
            <td>${d.nim || "-"}</td>
            <td>${d.tingkat_semester}</td>
            <td>Rp ${Number(d.total_harga).toLocaleString("id-ID")}</td>
            <td>${d.status_pembayaran}</td>
            <td>${d.tanggal_bayar}</td>
          </tr>
        `;
      });
    }

    document.getElementById("tunggakPageInfo").textContent =
      `Halaman ${json.page || tunggakPage} (Total: ${json.total ?? 0})`;
  } catch {
    showDashAlert("error", "Gagal memuat laporan BPP ditunda & gagal.");
  }
}

document.getElementById("btnLoadTunggak").addEventListener("click", () => {
  tunggakPage = 1;
  loadLaporanTunggak();
});
document.getElementById("tunggakPrev").addEventListener("click", () => {
  if (tunggakPage > 1) {
    tunggakPage--;
    loadLaporanTunggak();
  }
});
document.getElementById("tunggakNext").addEventListener("click", () => {
  tunggakPage++;
  loadLaporanTunggak();
});
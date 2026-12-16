const API_BASE = "http://localhost:8080";
const sessionRaw = localStorage.getItem("kampus_session");
const session = sessionRaw ? JSON.parse(sessionRaw) : null;

if (!session || session.role !== "dosen" || !session.id_dosen) {
  window.location.href = "login.html";
}

const dosenId = session.id_dosen;

document.getElementById("userInfo").textContent =
  `Login sebagai: ${session.username} | Role: ${session.role} | ID Dosen: ${dosenId}`;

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
    "X-User-Role": "dosen",
    "X-Dosen-ID": String(dosenId),
  };
}

document.querySelectorAll(".nav-btn").forEach((btn) => {
  btn.addEventListener("click", () => {
    document.querySelectorAll(".nav-btn").forEach((b) => b.classList.remove("active"));
    btn.classList.add("active");
    const target = btn.dataset.tab;
    ["prodi", "matakuliah", "top10"].forEach((tab) => {
      document.getElementById(`tab-${tab}`).classList.toggle("hidden", tab !== target);
    });
    if (target === "prodi") {
      loadProdiDosen();
    } else if (target === "matakuliah") {
      loadMkAmpu();
    } else if (target === "top10") {
      loadDropdownProdi();
    }
  });
});

async function loadProdiDosen() {
  try {
    const res = await fetch(`${API_BASE}/api/dosen/${dosenId}/prodi`, { headers: authHeaders() });
    const json = await res.json();
    if (!res.ok) {
      showDashAlert("error", json.error || "Gagal memuat daftar prodi dosen.");
      return;
    }

    const tbody = document.getElementById("prodiTableBody");
    tbody.innerHTML = "";
    const rows = json.prodi_dosen || [];
    if (!rows.length) {
      tbody.innerHTML = `<tr><td colspan="3">Belum ada prodi ditetapkan.</td></tr>`;
      return;
    }

    rows.forEach((p) => {
      const idRelasi = p.id_dp;
      const idProdi = p.id_prodi;
      const namaProdi = p.nama_prodi || `Prodi #${idProdi}`;
      tbody.innerHTML += `
        <tr>
          <td>${idProdi}</td>
          <td>${namaProdi}</td>
          <td><button type="button" class="btn-sm danger" onclick="hapusProdi(${idRelasi})">Hapus</button></td>
        </tr>
      `;
    });
  } catch {
    showDashAlert("error", "Gagal memuat daftar prodi dosen.");
  }
}

document.getElementById("prodiForm").addEventListener("submit", async (e) => {
  e.preventDefault();
  const idProdi = Number(document.getElementById("inputIdProdi").value);
  try {
    const res = await fetch(`${API_BASE}/api/dosen/prodi`, {
      method: "POST",
      headers: authHeaders(),
      body: JSON.stringify({ id_dosen: Number(dosenId), id_prodi: idProdi }),
    });
    const data = await res.json();
    if (!res.ok) {
      showDashAlert("error", data.error || "Gagal menetapkan prodi.");
      return;
    }
    showDashAlert("success", data.message || "Prodi berhasil ditetapkan.");
    e.target.reset();
    loadProdiDosen();
  } catch {
    showDashAlert("error", "Gagal menghubungi server.");
  }
});

window.hapusProdi = async function (idRelasi) {
  try {
    const res = await fetch(`${API_BASE}/api/dosen/prodi/${idRelasi}`, {
      method: "DELETE",
      headers: authHeaders(),
    });
    const data = await res.json();
    if (!res.ok) {
      showDashAlert("error", data.error || "Gagal menghapus prodi.");
      return;
    }
    showDashAlert("success", data.message || "Prodi dihapus.");
    loadProdiDosen();
  } catch {
    showDashAlert("error", "Gagal menghubungi server.");
  }
};

async function loadMkAmpu() {
  try {
    const res = await fetch(`${API_BASE}/api/dosen/${dosenId}/matakuliah`, { headers: authHeaders() });
    const json = await res.json();
    if (!res.ok) {
      showDashAlert("error", json.error || "Gagal memuat daftar mata kuliah ampu.");
      return;
    }

    const tbody = document.getElementById("mkAmpuTableBody");
    tbody.innerHTML = "";
    const rows = json.mk_diampu || [];
    if (!rows.length) {
      tbody.innerHTML = `<tr><td colspan="4">Belum ada mata kuliah ampu.</td></tr>`;
      return;
    }

    rows.forEach((mk) => {
      const idPengampu = mk.id_pengampu;
      const idMk = mk.id_matakuliah;
      const namaMk = mk.nama_matakuliah || `MK #${idMk}`;
      const sks = mk.jumlah_sks ?? "-";
      tbody.innerHTML += `
        <tr>
          <td>${idMk}</td>
          <td>${namaMk}</td>
          <td>${sks}</td>
          <td><button type="button" class="btn-sm danger" onclick="hapusMkAmpu(${idPengampu})">Hapus</button></td>
        </tr>
      `;
    });
  } catch {
    showDashAlert("error", "Gagal memuat daftar mata kuliah ampu.");
  }
}

document.getElementById("mkAmpuForm").addEventListener("submit", async (e) => {
  e.preventDefault();
  const idMk = Number(document.getElementById("inputIdMk").value);
  try {
    const res = await fetch(`${API_BASE}/api/dosen/matakuliah`, {
      method: "POST",
      headers: authHeaders(),
      body: JSON.stringify({ id_dosen: Number(dosenId), id_matakuliah: idMk }),
    });
    const data = await res.json();
    if (!res.ok) {
      showDashAlert("error", data.error || "Gagal menambahkan MK ampu.");
      return;
    }
    showDashAlert("success", data.message || "MK ampu ditambahkan.");
    e.target.reset();
    loadMkAmpu();
  } catch {
    showDashAlert("error", "Gagal menghubungi server.");
  }
});

window.hapusMkAmpu = async function (idPengampu) {
  try {
    const res = await fetch(`${API_BASE}/api/dosen/matakuliah/${idPengampu}`, {
      method: "DELETE",
      headers: authHeaders(),
    });
    const data = await res.json();
    if (!res.ok) {
      showDashAlert("error", data.error || "Gagal menghapus MK ampu.");
      return;
    }
    showDashAlert("success", data.message || "MK ampu dihapus.");
    loadMkAmpu();
  } catch {
    showDashAlert("error", "Gagal menghubungi server.");
  }
};

async function loadDropdownProdi() {
  const select = document.getElementById("selectProdiLaporan");
  try {
    const res = await fetch(`${API_BASE}/api/laporan/prodi`, { headers: authHeaders() });
    const json = await res.json();
    if (!res.ok) {
      showDashAlert("error", json.error || "Gagal memuat daftar prodi untuk laporan.");
      return;
    }
    const list = json.data || [];
    select.innerHTML = `<option value="">-- Pilih Prodi --</option>`;
    list.forEach((p) => {
      select.innerHTML += `<option value="${p.id_prodi}">${p.nama_prodi} (${p.nama_fakultas})</option>`;
    });
  } catch {
    showDashAlert("error", "Gagal memuat daftar prodi untuk laporan.");
  }
}

async function loadTop10Ipk() {
  const idProdi = document.getElementById("selectProdiLaporan").value;
  const tbody = document.getElementById("top10TableBody");
  if (!idProdi) {
    tbody.innerHTML = `<tr><td colspan="3">Silakan pilih prodi terlebih dahulu.</td></tr>`;
    return;
  }
  try {
    const res = await fetch(
      `${API_BASE}/api/dosen/laporan/top10-ipk?id_prodi=${encodeURIComponent(idProdi)}`,
      { headers: authHeaders() }
    );
    const json = await res.json();
    if (!res.ok) {
      showDashAlert("error", json.error || "Gagal memuat laporan Top 10 IPK.");
      return;
    }
    const rows = json.data || [];
    tbody.innerHTML = "";
    if (!rows.length) {
      tbody.innerHTML = `<tr><td colspan="3">Tidak ada data mahasiswa di prodi ini.</td></tr>`;
      return;
    }
    rows.forEach((m) => {
      tbody.innerHTML += `
        <tr>
          <td>${m.nama_lengkap}</td>
          <td>${m.nim}</td>
          <td>${Number(m.ipk).toFixed(2)}</td>
        </tr>
      `;
    });
  } catch {
    showDashAlert("error", "Gagal memuat laporan Top 10 IPK.");
  }
}

document.getElementById("btnLoadTop10").addEventListener("click", loadTop10Ipk);

loadProdiDosen();
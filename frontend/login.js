const API_BASE = "http://localhost:8080";

const tabLogin = document.getElementById("tabLogin");
const tabAktivasi = document.getElementById("tabAktivasi");
const loginForm = document.getElementById("loginForm");
const aktivasiForm = document.getElementById("aktivasiForm");
const alertBox = document.getElementById("alertBox");

function showAlert(type, message) {
  alertBox.className = `alert show ${type}`;
  alertBox.textContent = message;
}

function clearAlert() {
  alertBox.className = "alert";
  alertBox.textContent = "";
}

function bukaTabLogin() {
  clearAlert();
  tabLogin.classList.add("active");
  tabAktivasi.classList.remove("active");
  loginForm.classList.remove("hidden");
  aktivasiForm.classList.add("hidden");
}

function bukaTabAktivasi() {
  clearAlert();
  tabAktivasi.classList.add("active");
  tabLogin.classList.remove("active");
  aktivasiForm.classList.remove("hidden");
  loginForm.classList.add("hidden");
}

tabLogin.addEventListener("click", bukaTabLogin);
tabAktivasi.addEventListener("click", bukaTabAktivasi);

// ===================== LOGIN =====================
loginForm.addEventListener("submit", async (e) => {
  e.preventDefault();
  clearAlert();

  const btn = document.getElementById("loginBtn");
  btn.disabled = true;
  btn.textContent = "Memeriksa...";

  const payload = {
    username: document.getElementById("loginUsername").value.trim(),
    password: document.getElementById("loginPassword").value,
  };

  try {
    const res = await fetch(`${API_BASE}/api/auth/login`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload),
    });
    const data = await res.json();

    // Akun ada tetapi belum punya password -> arahkan ke tab Aktivasi
    if (res.status === 403 && data.kode === "belum_aktivasi") {
      bukaTabAktivasi();
      document.getElementById("aktUsername").value = payload.username;
      showAlert(
        "info",
        "Akun ini belum diaktivasi. Lengkapi data di bawah untuk membuat password pertama kali."
      );
      return;
    }

    if (!res.ok) {
      showAlert(
        "error",
        `${data.error || "Login gagal."} Jika belum memiliki akun, silakan konsultasi dengan admin.`
      );
      return;
    }

    localStorage.setItem("kampus_session", JSON.stringify(data));
    showAlert(
      "success",
      `Login berhasil sebagai ${data.role.toUpperCase()} (${data.username}). Mengarahkan...`
    );

    setTimeout(() => {
      if (data.role === "mahasiswa") {
        window.location.href = "dashboard_mahasiswa.html";
      } else if (data.role === "dosen") {
        window.location.href = "dashboard_dosen.html";
      } else if (data.role === "admin") {
        window.location.href = "dashboard_admin.html";
      }
    }, 700);
  } catch (err) {
    showAlert(
      "error",
      "Tidak dapat terhubung ke server backend (http://localhost:8080). Pastikan server Go sudah berjalan."
    );
  } finally {
    btn.disabled = false;
    btn.textContent = "Masuk";
  }
});

// ===================== AKTIVASI AKUN =====================
aktivasiForm.addEventListener("submit", async (e) => {
  e.preventDefault();
  clearAlert();

  const password = document.getElementById("aktPassword").value;
  const konfirmasi = document.getElementById("aktKonfirmasi").value;

  // Validasi di sisi browser (backend tetap memvalidasi ulang)
  if (password.length < 8 || !/[A-Za-z]/.test(password) || !/[0-9]/.test(password)) {
    showAlert("error", "Password minimal 8 karakter dan harus mengandung huruf dan angka.");
    return;
  }
  if (password !== konfirmasi) {
    showAlert("error", "Konfirmasi password tidak sama.");
    return;
  }

  const btn = document.getElementById("aktivasiBtn");
  btn.disabled = true;
  btn.textContent = "Memproses...";

  const payload = {
    username: document.getElementById("aktUsername").value.trim(),
    nomor_induk: document.getElementById("aktNomorInduk").value.trim(),
    tanggal_lahir: document.getElementById("aktTanggalLahir").value, // format YYYY-MM-DD
    password,
    konfirmasi_password: konfirmasi,
  };

  try {
    const res = await fetch(`${API_BASE}/api/auth/aktivasi`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload),
    });
    const data = await res.json();

    if (!res.ok) {
      showAlert("error", data.error || "Aktivasi gagal.");
      return;
    }

    const username = payload.username;
    aktivasiForm.reset();
    bukaTabLogin();
    document.getElementById("loginUsername").value = username;
    showAlert("success", `Akun "${username}" berhasil diaktivasi. Silakan login dengan password barumu.`);
  } catch (err) {
    showAlert("error", "Tidak dapat terhubung ke server backend (http://localhost:8080).");
  } finally {
    btn.disabled = false;
    btn.textContent = "Aktivasi Akun";
  }
});
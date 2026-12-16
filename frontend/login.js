const API_BASE = "http://localhost:8080";

const tabLogin = document.getElementById("tabLogin");
const tabSetPass = document.getElementById("tabSetPass");
const loginForm = document.getElementById("loginForm");
const setPasswordForm = document.getElementById("setPasswordForm");
const alertBox = document.getElementById("alertBox");

function showAlert(type, message) {
  alertBox.className = `alert show ${type}`;
  alertBox.textContent = message;
}

function clearAlert() {
  alertBox.className = "alert";
  alertBox.textContent = "";
}

tabLogin.addEventListener("click", () => {
  clearAlert();
  tabLogin.classList.add("active");
  tabSetPass.classList.remove("active");
  loginForm.classList.remove("hidden");
  setPasswordForm.classList.add("hidden");
});

tabSetPass.addEventListener("click", () => {
  clearAlert();
  tabSetPass.classList.add("active");
  tabLogin.classList.remove("active");
  setPasswordForm.classList.remove("hidden");
  loginForm.classList.add("hidden");
});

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

setPasswordForm.addEventListener("submit", async (e) => {
  e.preventDefault();
  clearAlert();

  const btn = document.getElementById("setPassBtn");
  btn.disabled = true;
  btn.textContent = "Menyimpan...";

  const payload = {
    username: document.getElementById("setUsername").value.trim(),
    new_password: document.getElementById("newPassword").value,
  };

  try {
    const res = await fetch(`${API_BASE}/api/auth/set-password`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload),
    });
    const data = await res.json();

    if (!res.ok) {
      showAlert("error", data.error || "Gagal menyimpan password.");
      return;
    }

    showAlert(
      "success",
      `Password untuk username "${data.username}" berhasil disimpan. Silakan pindah ke tab Login untuk masuk.`
    );
    setPasswordForm.reset();
  } catch (err) {
    showAlert("error", "Tidak dapat terhubung ke server backend (http://localhost:8080).");
  } finally {
    btn.disabled = false;
    btn.textContent = "Simpan Password";
  }
});
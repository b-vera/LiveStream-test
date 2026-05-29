function isValidEmail(email) {
  const regex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
  return regex.test(email);
}

function showError(element, message) {
  if (!element) return;
  element.textContent = message;
  element.style.display = "block";
}

function hideError(element) {
  if (!element) return;
  element.style.display = "none";
  element.textContent = "";
}

function initLoginForm() {
  const form = document.getElementById("loginForm");
  const loginBtn = document.getElementById("loginBtn");
  const errorBox = document.querySelector(".error-message");
  const emailInput = document.getElementById("email");
  const passwordInput = document.getElementById("password");

  if (!form) return;

  form.addEventListener("submit", async (e) => {
    e.preventDefault();

    const email = emailInput.value.trim();
    const password = passwordInput.value.trim();

    if (!email || !password) {
      showError(errorBox, "Por favor completa todos los campos");
      return;
    }

    if (!isValidEmail(email)) {
      showError(errorBox, "Email inválido");
      return;
    }

    loginBtn.disabled = true;
    loginBtn.textContent = "Iniciando sesión...";
    hideError(errorBox);

    const response = await login(email, password);
    if (!response.token) {
      showError(
        errorBox,
        response.error || "Email o contraseña incorrectos",
      );
      loginBtn.disabled = false;
      loginBtn.textContent = "Iniciar Sesión";
    }
  });

  emailInput.addEventListener("input", () => hideError(errorBox));
  passwordInput.addEventListener("input", () => hideError(errorBox));
}

function initSignupForm() {
  const form = document.getElementById("signupForm");
  const signupBtn = document.getElementById("signupBtn");
  const errorBox = document.querySelector(".error-message");
  const nombreInput = document.getElementById("nombre");
  const emailInput = document.getElementById("email");
  const passwordInput = document.getElementById("password");
  const confirmInput = document.getElementById("confirm");

  if (!form) return;

  form.addEventListener("submit", async (e) => {
    e.preventDefault();

    const nombre = nombreInput.value.trim();
    const email = emailInput.value.trim();
    const password = passwordInput.value.trim();
    const confirmPassword = confirmInput.value.trim();

    if (!nombre || !email || !password || !confirmPassword) {
      showError(errorBox, "Por favor completa todos los campos");
      return;
    }

    if (!isValidEmail(email)) {
      showError(errorBox, "Email inválido");
      return;
    }

    if (password.length < 6) {
      showError(errorBox, "La contraseña debe tener al menos 6 caracteres");
      return;
    }

    if (password !== confirmPassword) {
      showError(errorBox, "Las contraseñas no coinciden");
      return;
    }

    signupBtn.disabled = true;
    signupBtn.textContent = "Creando cuenta...";
    hideError(errorBox);

    const response = await signup(nombre, email, password);
    if (!response.token) {
      showError(errorBox, response.error || "Error al crear la cuenta");
      signupBtn.disabled = false;
      signupBtn.textContent = "Crear Cuenta";
    }
  });

  nombreInput.addEventListener("input", () => hideError(errorBox));
  emailInput.addEventListener("input", () => hideError(errorBox));
  passwordInput.addEventListener("input", () => hideError(errorBox));
  confirmInput.addEventListener("input", () => hideError(errorBox));
}

document.addEventListener("DOMContentLoaded", function () {
  if (document.getElementById("loginForm")) {
    initLoginForm();
  }

  if (document.getElementById("signupForm")) {
    initSignupForm();
  }
});

const API_URL = "";

async function signup(nombre, email, password) {
  try {
    const response = await fetch(`${API_URL}/api/signup`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ nombre, email, password }),
    });

    const data = await response.json();

    if (response.ok && data.token) {
      localStorage.setItem("token", data.token);
      window.location.href = "/player.html";
    }

    return data;
  } catch (error) {
    console.error("Error en signup:", error);
    return { error: "Error de conexión" };
  }
}

async function login(email, password) {
  try {
    const response = await fetch(`${API_URL}/api/login`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ email, password }),
    });

    const data = await response.json();

    if (response.ok && data.token) {
      localStorage.setItem("token", data.token);
      window.location.href = "/player.html";
    }

    return data;
  } catch (error) {
    console.error("Error en login:", error);
    return { error: "Error de conexión" };
  }
}

function getToken() {
  return localStorage.getItem("token");
}

function logout() {
  localStorage.removeItem("token");
  window.location.href = "/index.html";
}

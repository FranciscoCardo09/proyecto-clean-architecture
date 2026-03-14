// ===== API =====
const API_BASE = 'http://localhost:8080';

window.currentUser = window.currentUser || null;

async function apiFetch(path, options = {}) {
  const headers = { 'Content-Type': 'application/json', ...(options.headers || {}) };
  if (window.currentUser) {
    headers['X-User-ID'] = window.currentUser.id;
  }
  return fetch(API_BASE + path, { ...options, headers });
}

// window.currentUser debe ser seteado por el servidor externo antes de cargar este script:
// <script> window.currentUser = { id: "uuid", name: "Nombre" }; </script>

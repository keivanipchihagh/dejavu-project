export const API_BASE = import.meta.env.VITE_API_BASE ?? "/api/v1";

async function fetchJson(path) {
  const headers = { "Content-Type": "application/json" };
  const token = localStorage.getItem("token");
  if (token) headers["Authorization"] = `Bearer ${token}`;
  const res = await fetch(`${API_BASE}${path}`, { headers });
  if (!res.ok) throw new Error(`API ${res.status}`);
  return res.json();
}

export async function api(path) {
  return fetchJson(path);
}

import { mockApi } from "./mock.js";

export const API_BASE = import.meta.env.VITE_API_BASE ?? "/api/v1";

/** When true (default), use in-memory mock for all paths except list endpoints that always hit Artemis. Set `VITE_USE_MOCK=false` to call the backend for every resource. */
export const USE_MOCK = import.meta.env.VITE_USE_MOCK !== "false";

async function fetchJson(path) {
  const res = await fetch(`${API_BASE}${path}`, { headers: { "Content-Type": "application/json" } });
  if (!res.ok) throw new Error(`API ${res.status}`);
  return res.json();
}

/** Strategies, indicators, and backtests list always load from the backend. Other paths use mock when USE_MOCK is true. */
export async function api(path) {
  if (path === "/indicators/list" || path === "/strategies/list" || path === "/backtests/list") return fetchJson(path);
  if (USE_MOCK) return mockApi(path);
  return fetchJson(path);
}

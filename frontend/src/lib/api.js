/**
 * Thin fetch wrapper for the artemis HTTP API.
 *
 * The base path is provided at build time via VITE_API_BASE (defaults to
 * "/api/v1"). In production the Node server on the same origin proxies
 * "/api" to artemis, so relative URLs work both locally and in container.
 *
 * Auth: token storage lives here so every fetch automatically attaches
 * Authorization: Bearer <token> when a token is set. AuthContext owns
 * the lifecycle (setToken on login, clearToken on logout / 401).
 */

const BASE = (import.meta.env?.VITE_API_BASE || '/api/v1').replace(/\/$/, '');

export class ApiError extends Error {
  constructor(message, { status, body } = {}) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
    this.body = body;
  }
}

let authToken = null;
let onUnauthorized = null;

/** Set the bearer token; null clears. */
export function setAuthToken(token) {
  authToken = token || null;
}

/**
 * Register a callback invoked whenever a request returns 401. Use this
 * from AuthContext to drop the user back to the landing page.
 */
export function setUnauthorizedHandler(fn) {
  onUnauthorized = typeof fn === 'function' ? fn : null;
}

async function request(path, { method = 'GET', body, signal } = {}) {
  const url = `${BASE}${path}`;
  const headers = {};
  if (body) headers['content-type'] = 'application/json';
  if (authToken) headers['authorization'] = `Bearer ${authToken}`;
  let res;
  try {
    res = await fetch(url, {
      method,
      signal,
      headers,
      body: body ? JSON.stringify(body) : undefined,
    });
  } catch (err) {
    if (err?.name === 'AbortError') throw err;
    throw new ApiError('network error', { status: 0 });
  }

  let payload = null;
  const text = await res.text();
  if (text) {
    try {
      payload = JSON.parse(text);
    } catch {
      payload = text;
    }
  }

  if (!res.ok) {
    if (res.status === 401 && onUnauthorized) onUnauthorized();
    throw new ApiError(`${method} ${path} → ${res.status}`, { status: res.status, body: payload });
  }
  return payload ?? {};
}

/* ---------- Auth ---------- */

/**
 * POST /auth/login — returns { accessToken, user }. The caller is
 * responsible for stashing the token via setAuthToken so subsequent
 * calls are authenticated.
 */
export function login(email, password, signal) {
  return request('/auth/login', {
    method: 'POST',
    body: { email, password },
    signal,
  });
}

/**
 * POST /auth/logout — revokes the caller's session on the server. The
 * server uses the bearer token's session id to write a Redis denylist
 * entry that survives until the token's natural exp.
 *
 * Callers should treat this as best-effort: regardless of outcome,
 * delete the local token and route to landing. A network failure
 * still leaves the user logged out locally; the server-side revoke
 * is defense-in-depth for someone who already has a copy of the
 * token.
 */
export function logout(signal) {
  return request('/auth/logout', { method: 'POST', body: {}, signal });
}

/**
 * POST /auth/register — returns {}. Doesn't auto-login; the UI calls
 * login() right after to get a token.
 */
export function register({ firstName, lastName, email, password }, signal) {
  return request('/auth/register', {
    method: 'POST',
    body: {
      firstName,
      lastName,
      email,
      password,
    },
    signal,
  });
}

/* ---------- Indicators ---------- */

/**
 * GET /indicators/list — returns summaries: {id, name, acronym, category, tags}
 * Description and parameters are omitted (need a Get call).
 */
export function listIndicators(signal) {
  return request('/indicators/list', { signal }).then((r) => r.indicators ?? []);
}

/** GET /indicators/get/{id} — returns full indicator including parameters. */
export function getIndicator(id, signal) {
  return request(`/indicators/get/${encodeURIComponent(id)}`, { signal })
    .then((r) => r.indicator);
}

/* ---------- Strategies ---------- */

export function listStrategies(signal) {
  return request('/strategies/list', { signal }).then((r) => r.strategies ?? []);
}

export function getStrategy(id, signal) {
  return request(`/strategies/get/${encodeURIComponent(id)}`, { signal })
    .then((r) => r.strategy);
}

/* ---------- Brokers ---------- */

/**
 * GET /brokers/list — returns enabled brokers as { id, name }.
 */
export function listBrokers(signal) {
  return request('/brokers/list', { signal }).then((r) => r.brokers ?? []);
}

/* ---------- Markets ---------- */

/**
 * GET /markets/list — returns enabled markets as
 *   { id, brokerId, symbol, base, enabled }.
 *
 * The broker name lives on /brokers/list — the caller joins by brokerId.
 */
export function listMarkets(signal) {
  return request('/markets/list', { signal }).then((r) => r.markets ?? []);
}

/* ---------- Timeframes ---------- */

/**
 * GET /timeframes/list — returns all enabled timeframes
 *   { id: int32, acronym: "1m", name: "1 Minute", seconds: int64, enabled: bool }
 */
export function listTimeframes(signal) {
  return request('/timeframes/list', { signal }).then((r) => r.timeframes ?? []);
}

/* ---------- Candlesticks ---------- */

/**
 * POST /candlesticks/list — returns historical candles for a (broker,
 * market, timeframe) selector. The backend caps the response at a fixed
 * bar count (see candlestick repo). `from` / `to` are optional Unix
 * seconds; omit both for "most recent N bars".
 */
export function listCandlesticks(selector, signal) {
  return request('/candlesticks/list', {
    method: 'POST',
    body: { candlestick_selector: selector },
    signal,
  }).then((r) => r.candlesticks ?? []);
}

/** POST /candlesticks/count — returns the number of candles for a selector. */
export function countCandlesticks(selector, signal) {
  return request('/candlesticks/count', {
    method: 'POST',
    body: { candlestick_selector: selector },
    signal,
  }).then((r) => Number(r.count ?? 0));
}

/* ---------- Backtests ---------- */

/**
 * GET /backtests/list — returns all past runs as full Backtest records
 * (signals, positions, metrics, parameters). No paging on the backend
 * yet, so we render whatever comes back.
 */
export function listBacktests(signal) {
  return request('/backtests/list', { signal }).then((r) => r.backtests ?? []);
}

/** GET /backtests/get/:id — full result for a single run. */
export function getBacktest(id, signal) {
  return request(`/backtests/get/${encodeURIComponent(id)}`, { signal })
    .then((r) => r.backtest);
}

/**
 * POST /backtests/run — runs a strategy against candles fetched server-side
 * from the candlestick selector, and returns the persisted Backtest.
 *
 *   strategyId            string
 *   parameters            { [paramName]: any }   — strategy params
 *   backtestParameters    { capital, commissionPtc, slippage, riskPerTrade }
 *   candlestickSelector   { broker_id, market_id, timeframe_id, from?, to? }
 */
export function runBacktest({ strategyId, parameters, backtestParameters, candlestickSelector }, signal) {
  return request('/backtests/run', {
    method: 'POST',
    body: {
      strategyId,
      parameters,
      backtest_parameters: backtestParameters,
      candlestick_selector: candlestickSelector,
    },
    signal,
  }).then((r) => r.backtest);
}

/** DELETE /backtests/{id}. Returns empty object on success; throws ApiError otherwise. */
export function deleteBacktest(id, signal) {
  return request(`/backtests/${encodeURIComponent(id)}`, { method: 'DELETE', signal });
}

/* ---------- Optimizations ---------- */

/**
 * GET /optimizations/list — all optimization runs for the authenticated user.
 * Each Optimization carries a Strategy, a CandlestickSelector, and the child
 * Backtest array (one per parameter combination from the grid search).
 */
export function listOptimizations(signal) {
  return request('/optimizations/list', { signal }).then((r) => r.optimizations ?? []);
}

/** GET /optimizations/get/:id — full optimization record. */
export function getOptimization(id, signal) {
  return request(`/optimizations/get/${encodeURIComponent(id)}`, { signal })
    .then((r) => r.optimization);
}

/**
 * POST /optimizations/run — grid-search a strategy over the supplied parameter
 * grid. The backend fetches candles via the selector (mirrors RunBacktest).
 *
 *   strategyId            string
 *   parameters            { [paramName]: any[] }  — list of candidate values per param
 *   backtestParameters    { capital, commissionPtc, slippage, riskPerTrade, ... }
 *   candlestickSelector   { broker_id, market_id, timeframe_id, from?, to? }
 */
export function runOptimization({ strategyId, parameters, backtestParameters, candlestickSelector, sampleRate }, signal) {
  return request('/optimizations/run', {
    method: 'POST',
    body: {
      strategyId,
      parameters,
      backtest_parameters: backtestParameters,
      candlestick_selector: candlestickSelector,
      ...(sampleRate != null && { sample_rate: sampleRate }),
    },
    signal,
  }).then((r) => r.optimization);
}

/** DELETE /optimizations/{id}. Empty body on success. */
export function deleteOptimization(id, signal) {
  return request(`/optimizations/${encodeURIComponent(id)}`, { method: 'DELETE', signal });
}

/* ---------- Walk-Forwards ---------- */

/**
 * GET /walk-forwards/list — all walk-forward runs for the authenticated user.
 * Each WalkForward carries a Strategy, CandlestickSelector, WalkForwardConfig,
 * and an array of Segments (each segment = an IS Optimization + an OOS Backtest).
 */
export function listWalkForwards(signal) {
  return request('/walk-forwards/list', { signal }).then((r) => r.walkForwards ?? []);
}

/** GET /walk-forwards/get/:id — full walk-forward record. */
export function getWalkForward(id, signal) {
  return request(`/walk-forwards/get/${encodeURIComponent(id)}`, { signal })
    .then((r) => r.walkForward);
}

/**
 * POST /walk-forwards/run — schedule walk-forward analysis. Same shape as
 * runOptimization plus a `config` object with is/oos/step durations
 * (seconds) and a mode (rolling | anchored).
 *
 *   strategyId            string
 *   parameters            { [name]: any[] }  — same grid format as optimization
 *   backtestParameters    { capital, commissionPtc, slippage, riskPerTrade, ... }
 *   candlestickSelector   { broker_id, market_id, timeframe_id, from, to }
 *   sampleRate            (0, 1]; applied per IS optimization
 *   config                { is_window_seconds, oos_window_seconds, step_seconds, mode }
 */
export function runWalkForward({ strategyId, parameters, backtestParameters, candlestickSelector, sampleRate, config }, signal) {
  return request('/walk-forwards/run', {
    method: 'POST',
    body: {
      strategyId,
      parameters,
      backtest_parameters: backtestParameters,
      candlestick_selector: candlestickSelector,
      ...(sampleRate != null && { sample_rate: sampleRate }),
      config,
    },
    signal,
  }).then((r) => r.walkForward);
}

/** DELETE /walk-forwards/{id}. Empty body on success. */
export function deleteWalkForward(id, signal) {
  return request(`/walk-forwards/${encodeURIComponent(id)}`, { method: 'DELETE', signal });
}

/* ---------- Health ---------- */

export function health(signal) {
  return request('/health', { signal });
}

/* ---------- Newsletter ---------- */

/**
 * POST /newsletters/create — public endpoint. Accepts { email } and returns
 * an empty body on success. Used from the landing page.
 */
export function subscribeNewsletter(email, signal) {
  return request('/newsletters/create', {
    method: 'POST',
    body: { email },
    signal,
  });
}

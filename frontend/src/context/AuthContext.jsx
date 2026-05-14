import { createContext, useCallback, useContext, useEffect, useMemo, useState } from 'react';
import * as api from '../lib/api';

const AuthContext = createContext(null);

const STORAGE_KEY = 'dejavu.auth';

/**
 * Owns the auth lifecycle: token + current user, persisted to
 * localStorage so reloads stay logged in. The token is also handed to
 * lib/api so every fetch automatically attaches Authorization. A 401
 * from any request triggers logout and bounces the user back to the
 * landing page (handled in App.jsx by routing on `user`).
 *
 * Exposes:
 *   user             — { id, firstName, lastName, email } or null
 *   token            — string or null
 *   isLoading        — true on first mount while we hydrate from storage
 *   login(email, pw) — promise; sets user+token on success
 *   register(...)    — promise; auto-logs-in on success
 *   logout()         — clears both
 */
export function AuthProvider({ children }) {
  const [user, setUser] = useState(null);
  const [token, setToken] = useState(null);
  const [isLoading, setLoading] = useState(true);

  // Hydrate from localStorage on mount.
  useEffect(() => {
    try {
      const raw = window.localStorage.getItem(STORAGE_KEY);
      if (raw) {
        const parsed = JSON.parse(raw);
        if (parsed?.token && parsed?.user) {
          setUser(parsed.user);
          setToken(parsed.token);
          api.setAuthToken(parsed.token);
        }
      }
    } catch {
      // Corrupt entry — drop it.
      window.localStorage.removeItem(STORAGE_KEY);
    }
    setLoading(false);
  }, []);

  const persist = useCallback((nextToken, nextUser) => {
    api.setAuthToken(nextToken);
    setToken(nextToken);
    setUser(nextUser);
    if (nextToken && nextUser) {
      window.localStorage.setItem(STORAGE_KEY, JSON.stringify({ token: nextToken, user: nextUser }));
    } else {
      window.localStorage.removeItem(STORAGE_KEY);
    }
  }, []);

  const login = useCallback(async (email, password) => {
    const resp = await api.login(email, password);
    persist(resp.accessToken, resp.user);
    return resp.user;
  }, [persist]);

  const register = useCallback(async ({ firstName, lastName, email, password }) => {
    await api.register({ firstName, lastName, email, password });
    // Auto-login so the user lands inside the app immediately.
    return login(email, password);
  }, [login]);

  const logout = useCallback(async () => {
    // Fire the server-side revoke first while the token is still
    // valid; ignore the outcome so a network blip doesn't strand the
    // user in a half-logged-out state. The local clear below is the
    // user-facing guarantee.
    try { await api.logout(); } catch { /* best-effort */ }
    persist(null, null);
  }, [persist]);

  // 401 from any request → drop credentials so the router shows landing.
  useEffect(() => {
    api.setUnauthorizedHandler(() => persist(null, null));
    return () => api.setUnauthorizedHandler(null);
  }, [persist]);

  const value = useMemo(
    () => ({ user, token, isLoading, login, register, logout }),
    [user, token, isLoading, login, register, logout],
  );
  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth() {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error('useAuth must be used inside AuthProvider');
  return ctx;
}

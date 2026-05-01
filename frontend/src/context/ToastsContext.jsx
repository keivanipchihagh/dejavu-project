import { createContext, useCallback, useContext, useMemo, useRef, useState } from 'react';

const ToastsContext = createContext(null);

const DEFAULT_TTL_MS = 6000;

let nextId = 1;

/**
 * Lightweight toasts. `pushToast({ kind, message, ttl })` returns the id;
 * `dismiss(id)` clears it early. Toasts auto-expire after `ttl` ms.
 *
 * Three kinds: 'error' | 'success' | 'info'. Anything else maps to 'info'.
 */
export function ToastsProvider({ children }) {
  const [toasts, setToasts] = useState([]);
  const timers = useRef(new Map());

  const dismiss = useCallback((id) => {
    setToasts((arr) => arr.filter((t) => t.id !== id));
    const t = timers.current.get(id);
    if (t) {
      clearTimeout(t);
      timers.current.delete(id);
    }
  }, []);

  const pushToast = useCallback((toast) => {
    const id = `t-${nextId++}`;
    const ttl = toast.ttl ?? DEFAULT_TTL_MS;
    const kind = toast.kind === 'error' || toast.kind === 'success'
      ? toast.kind
      : 'info';
    const item = {
      id,
      kind,
      title: toast.title,
      message: toast.message ?? '',
    };
    setToasts((arr) => [...arr, item]);
    if (ttl > 0) {
      timers.current.set(id, setTimeout(() => dismiss(id), ttl));
    }
    return id;
  }, [dismiss]);

  const value = useMemo(
    () => ({ toasts, pushToast, dismiss }),
    [toasts, pushToast, dismiss],
  );

  return <ToastsContext.Provider value={value}>{children}</ToastsContext.Provider>;
}

export function useToasts() {
  const ctx = useContext(ToastsContext);
  if (!ctx) throw new Error('useToasts must be used inside ToastsProvider');
  return ctx;
}

/**
 * Format an ApiError (or plain Error) into a toast-ready { title, message }.
 * Surfaces the backend's error body when present so users see the real cause.
 */
export function toastFromError(err, fallbackTitle = 'Request failed') {
  const status = err?.status;
  let message = '';
  if (err?.body) {
    if (typeof err.body === 'string') message = err.body;
    else if (typeof err.body === 'object') {
      message = err.body.message || err.body.error || JSON.stringify(err.body);
    }
  }
  if (!message) message = err?.message || 'unexpected error';
  const title = status ? `${fallbackTitle} (${status})` : fallbackTitle;
  return { kind: 'error', title, message };
}

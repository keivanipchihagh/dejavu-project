import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState } from 'react';
import * as api from '../lib/api';
import { normalizeIndicator } from '../lib/normalize';
import { toastFromError, useToasts } from './ToastsContext';

const IndicatorsCatalogContext = createContext(null);

/**
 * Lazy catalog cache for indicators.
 *
 *   - `summaries`: list of {id, name, acronym, category, tags}, fetched
 *     on first call to `ensureSummaries()` (idempotent).
 *   - `details`: Map<id, FullIndicator>, populated on first call to
 *     `ensureDetails(id)`.
 *
 * Components read `summaries` / `getDetails(id)` synchronously. When a
 * detail is missing, callers should `await ensureDetails(id)` before
 * rendering forms that need parameters.
 */
export function IndicatorsCatalogProvider({ children }) {
  const { pushToast } = useToasts();
  const [summaries, setSummaries] = useState(null);   // null | array
  const [summariesError, setSummariesError] = useState(null);
  const [summariesLoading, setSummariesLoading] = useState(false);
  const [details, setDetails] = useState({});         // id → normalized indicator
  const summariesPromise = useRef(null);
  const detailPromises = useRef(new Map());

  const ensureSummaries = useCallback(() => {
    if (summaries) return Promise.resolve(summaries);
    if (summariesPromise.current) return summariesPromise.current;
    setSummariesLoading(true);
    summariesPromise.current = api.listIndicators()
      .then((list) => {
        const norm = list.map((i) => ({
          id: i.id,
          name: i.name,
          acronym: i.acronym,
          category: i.category ?? '',
          tags: i.tags ?? [],
        }));
        setSummaries(norm);
        setSummariesError(null);
        return norm;
      })
      .catch((err) => {
        setSummariesError(err);
        pushToast(toastFromError(err, 'Failed to load indicators'));
        throw err;
      })
      .finally(() => {
        setSummariesLoading(false);
        summariesPromise.current = null;
      });
    return summariesPromise.current;
  }, [summaries, pushToast]);

  // Kick off the list fetch as soon as the provider mounts so the
  // catalog modal opens with data already in hand.
  useEffect(() => {
    ensureSummaries().catch(() => { /* surfaced via summariesError */ });
  }, [ensureSummaries]);

  const ensureDetails = useCallback((id) => {
    if (!id) return Promise.resolve(null);
    if (details[id]) return Promise.resolve(details[id]);
    const pending = detailPromises.current.get(id);
    if (pending) return pending;
    const p = api.getIndicator(id)
      .then((raw) => {
        const norm = normalizeIndicator(raw);
        setDetails((d) => ({ ...d, [id]: norm }));
        return norm;
      })
      .catch((err) => {
        pushToast(toastFromError(err, `Failed to load indicator "${id}"`));
        throw err;
      })
      .finally(() => detailPromises.current.delete(id));
    detailPromises.current.set(id, p);
    return p;
  }, [details, pushToast]);

  /** Synchronous read; returns null when not yet fetched. */
  const getDetails = useCallback((id) => details[id] ?? null, [details]);

  /** Synchronous read of a summary (light shape). Useful for legend chips. */
  const getSummary = useCallback(
    (id) => summaries?.find((s) => s.id === id) ?? null,
    [summaries],
  );

  const value = useMemo(
    () => ({
      summaries,
      summariesError,
      summariesLoading,
      ensureSummaries,
      ensureDetails,
      getDetails,
      getSummary,
    }),
    [summaries, summariesError, summariesLoading, ensureSummaries, ensureDetails, getDetails, getSummary],
  );

  return (
    <IndicatorsCatalogContext.Provider value={value}>
      {children}
    </IndicatorsCatalogContext.Provider>
  );
}

export function useIndicatorsCatalog() {
  const ctx = useContext(IndicatorsCatalogContext);
  if (!ctx) throw new Error('useIndicatorsCatalog must be used inside IndicatorsCatalogProvider');
  return ctx;
}

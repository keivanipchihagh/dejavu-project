import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState } from 'react';
import * as api from '../lib/api';
import { normalizeStrategy } from '../lib/normalize';
import { toastFromError, useToasts } from './ToastsContext';

const StrategiesCatalogContext = createContext(null);

/**
 * Lazy catalog cache for strategies. Mirrors IndicatorsCatalogContext.
 */
export function StrategiesCatalogProvider({ children }) {
  const { pushToast } = useToasts();
  const [summaries, setSummaries] = useState(null);
  const [summariesError, setSummariesError] = useState(null);
  const [summariesLoading, setSummariesLoading] = useState(false);
  const [details, setDetails] = useState({});
  const summariesPromise = useRef(null);
  const detailPromises = useRef(new Map());

  const ensureSummaries = useCallback(() => {
    if (summaries) return Promise.resolve(summaries);
    if (summariesPromise.current) return summariesPromise.current;
    setSummariesLoading(true);
    summariesPromise.current = api.listStrategies()
      .then((list) => {
        const norm = list.map((s) => ({
          id: s.id,
          name: s.name,
          acronym: s.acronym,
          category: s.category ?? '',
          tags: s.tags ?? [],
        }));
        setSummaries(norm);
        setSummariesError(null);
        return norm;
      })
      .catch((err) => {
        setSummariesError(err);
        pushToast(toastFromError(err, 'Failed to load strategies'));
        throw err;
      })
      .finally(() => {
        setSummariesLoading(false);
        summariesPromise.current = null;
      });
    return summariesPromise.current;
  }, [summaries, pushToast]);

  // Kick off the list fetch on mount so the catalog opens hot.
  useEffect(() => {
    ensureSummaries().catch(() => { /* surfaced via summariesError */ });
  }, [ensureSummaries]);

  const ensureDetails = useCallback((id) => {
    if (!id) return Promise.resolve(null);
    if (details[id]) return Promise.resolve(details[id]);
    const pending = detailPromises.current.get(id);
    if (pending) return pending;
    const p = api.getStrategy(id)
      .then((raw) => {
        const norm = normalizeStrategy(raw);
        setDetails((d) => ({ ...d, [id]: norm }));
        return norm;
      })
      .catch((err) => {
        pushToast(toastFromError(err, `Failed to load strategy "${id}"`));
        throw err;
      })
      .finally(() => detailPromises.current.delete(id));
    detailPromises.current.set(id, p);
    return p;
  }, [details, pushToast]);

  const getDetails = useCallback((id) => details[id] ?? null, [details]);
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
    <StrategiesCatalogContext.Provider value={value}>
      {children}
    </StrategiesCatalogContext.Provider>
  );
}

export function useStrategiesCatalog() {
  const ctx = useContext(StrategiesCatalogContext);
  if (!ctx) throw new Error('useStrategiesCatalog must be used inside StrategiesCatalogProvider');
  return ctx;
}

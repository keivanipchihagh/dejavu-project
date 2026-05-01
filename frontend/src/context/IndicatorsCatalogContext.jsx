import { createContext, useCallback, useContext, useEffect, useMemo } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import * as api from '../lib/api';
import { qk } from '../lib/queryClient';
import { normalizeIndicator } from '../lib/normalize';
import { toastFromError, useToasts } from './ToastsContext';

const IndicatorsCatalogContext = createContext(null);

/**
 * Lazy catalog cache for indicators, backed by TanStack Query.
 *
 * Public surface (preserved for callers):
 *   - `summaries`             — array | null while loading
 *   - `summariesLoading`      — true on the very first fetch
 *   - `summariesError`        — Error | null
 *   - `ensureSummaries()`     — promise<array>; idempotent
 *   - `ensureDetails(id)`     — promise<full>; idempotent + cached
 *   - `getDetails(id)`        — sync read of cached full record (null when absent)
 *   - `getSummary(id)`        — sync read of cached summary (null when absent)
 */
export function IndicatorsCatalogProvider({ children }) {
  const { pushToast } = useToasts();
  const queryClient = useQueryClient();

  const summariesQuery = useQuery({
    queryKey: qk.indicators(),
    queryFn: () => api.listIndicators().then((list) =>
      list.map((i) => ({
        id: i.id,
        name: i.name,
        acronym: i.acronym,
        category: i.category ?? '',
        tags: i.tags ?? [],
      })),
    ),
  });

  // Surface fetch failures as toasts.
  useEffect(() => {
    if (summariesQuery.error) {
      pushToast(toastFromError(summariesQuery.error, 'Failed to load indicators'));
    }
  }, [summariesQuery.error, pushToast]);

  const ensureSummaries = useCallback(
    () => queryClient.fetchQuery({
      queryKey: qk.indicators(),
      queryFn: () => api.listIndicators().then((list) =>
        list.map((i) => ({
          id: i.id,
          name: i.name,
          acronym: i.acronym,
          category: i.category ?? '',
          tags: i.tags ?? [],
        })),
      ),
    }).catch((err) => {
      pushToast(toastFromError(err, 'Failed to load indicators'));
      throw err;
    }),
    [queryClient, pushToast],
  );

  const ensureDetails = useCallback(
    (id) => {
      if (!id) return Promise.resolve(null);
      return queryClient.fetchQuery({
        queryKey: qk.indicator(id),
        queryFn: () => api.getIndicator(id).then(normalizeIndicator),
      }).catch((err) => {
        pushToast(toastFromError(err, `Failed to load indicator "${id}"`));
        throw err;
      });
    },
    [queryClient, pushToast],
  );

  const getDetails = useCallback(
    (id) => (id ? queryClient.getQueryData(qk.indicator(id)) ?? null : null),
    [queryClient],
  );

  const getSummary = useCallback(
    (id) => summariesQuery.data?.find((s) => s.id === id) ?? null,
    [summariesQuery.data],
  );

  const value = useMemo(
    () => ({
      summaries:        summariesQuery.data ?? null,
      summariesLoading: summariesQuery.isLoading,
      summariesError:   summariesQuery.error ?? null,
      ensureSummaries,
      ensureDetails,
      getDetails,
      getSummary,
    }),
    [summariesQuery.data, summariesQuery.isLoading, summariesQuery.error,
     ensureSummaries, ensureDetails, getDetails, getSummary],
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

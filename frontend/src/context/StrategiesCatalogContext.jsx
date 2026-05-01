import { createContext, useCallback, useContext, useEffect, useMemo } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import * as api from '../lib/api';
import { qk } from '../lib/queryClient';
import { normalizeStrategy } from '../lib/normalize';
import { toastFromError, useToasts } from './ToastsContext';

const StrategiesCatalogContext = createContext(null);

/** Same shape as IndicatorsCatalogContext — see that file for the contract. */
export function StrategiesCatalogProvider({ children }) {
  const { pushToast } = useToasts();
  const queryClient = useQueryClient();

  const summariesQuery = useQuery({
    queryKey: qk.strategies(),
    queryFn: () => api.listStrategies().then((list) =>
      list.map((s) => ({
        id: s.id,
        name: s.name,
        acronym: s.acronym,
        category: s.category ?? '',
        tags: s.tags ?? [],
      })),
    ),
  });

  useEffect(() => {
    if (summariesQuery.error) {
      pushToast(toastFromError(summariesQuery.error, 'Failed to load strategies'));
    }
  }, [summariesQuery.error, pushToast]);

  const ensureSummaries = useCallback(
    () => queryClient.fetchQuery({
      queryKey: qk.strategies(),
      queryFn: () => api.listStrategies().then((list) =>
        list.map((s) => ({
          id: s.id,
          name: s.name,
          acronym: s.acronym,
          category: s.category ?? '',
          tags: s.tags ?? [],
        })),
      ),
    }).catch((err) => {
      pushToast(toastFromError(err, 'Failed to load strategies'));
      throw err;
    }),
    [queryClient, pushToast],
  );

  const ensureDetails = useCallback(
    (id) => {
      if (!id) return Promise.resolve(null);
      return queryClient.fetchQuery({
        queryKey: qk.strategy(id),
        queryFn: () => api.getStrategy(id).then(normalizeStrategy),
      }).catch((err) => {
        pushToast(toastFromError(err, `Failed to load strategy "${id}"`));
        throw err;
      });
    },
    [queryClient, pushToast],
  );

  const getDetails = useCallback(
    (id) => (id ? queryClient.getQueryData(qk.strategy(id)) ?? null : null),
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

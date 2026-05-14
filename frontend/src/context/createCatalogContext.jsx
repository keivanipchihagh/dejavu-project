import { createContext, useCallback, useContext, useEffect, useMemo } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { toastFromError, useToasts } from './ToastsContext';

/**
 * Factory for the "catalog with summaries + lazy details" pattern.
 *
 * Used by indicators and strategies; any future resource that exposes a
 * /list endpoint returning summaries plus a /get/{id} endpoint returning
 * full records can plug in here.
 *
 * Each catalog context exposes:
 *   summaries        — array | null while loading
 *   summariesLoading — true on the very first fetch
 *   summariesError   — Error | null
 *   ensureSummaries  — promise<array>; idempotent
 *   ensureDetails    — promise<full>; idempotent + cached
 *   getDetails(id)   — sync read of cached full record (null when absent)
 *   getSummary(id)   — sync read of cached summary (null when absent)
 *
 * Config:
 *   listKey        — query key for the summaries list (e.g. ['indicators'])
 *   listFn         — () => Promise<rawArray>; must return raw API shape
 *   normalizeListItem — (raw) => summary; called per item after listFn
 *   detailKey      — (id) => query key for a single record
 *   detailFn       — (id) => Promise<rawFull>
 *   normalizeDetail — (raw) => full; called on successful detail fetch
 *   listToastTitle — string for the failure toast
 *   detailToastTitle — (id) => string for the failure toast
 */
export function createCatalogContext({
  listKey,
  listFn,
  normalizeListItem,
  detailKey,
  detailFn,
  normalizeDetail,
  listToastTitle,
  detailToastTitle,
}) {
  const Ctx = createContext(null);

  function Provider({ children }) {
    const { pushToast } = useToasts();
    const queryClient = useQueryClient();

    // Lazy: don't background-fetch the summaries list on provider
    // mount. Callers that need the list (the catalog modal, run
    // modals' strategy picker) call ensureSummaries() in their open
    // effect; chart/legend code that only reads `getSummary(id)` for
    // display falls back to null gracefully until a fetch lands.
    //
    // `enabled: false` keeps useQuery as a passive observer of the
    // cache — it still surfaces data/error to consumers but never
    // triggers its own network call. ensureSummaries below uses
    // fetchQuery so the call is direct + idempotent.
    const summariesQuery = useQuery({
      queryKey: listKey,
      queryFn: () => listFn().then((list) => list.map(normalizeListItem)),
      enabled: false,
    });

    useEffect(() => {
      if (summariesQuery.error) {
        pushToast(toastFromError(summariesQuery.error, listToastTitle));
      }
    }, [summariesQuery.error, pushToast]);

    const ensureSummaries = useCallback(
      () => queryClient.fetchQuery({
        queryKey: listKey,
        queryFn: () => listFn().then((list) => list.map(normalizeListItem)),
      }).catch((err) => {
        pushToast(toastFromError(err, listToastTitle));
        throw err;
      }),
      [queryClient, pushToast],
    );

    const ensureDetails = useCallback(
      (id) => {
        if (!id) return Promise.resolve(null);
        return queryClient.fetchQuery({
          queryKey: detailKey(id),
          queryFn: () => detailFn(id).then(normalizeDetail),
        }).catch((err) => {
          pushToast(toastFromError(err, detailToastTitle(id)));
          throw err;
        });
      },
      [queryClient, pushToast],
    );

    const getDetails = useCallback(
      (id) => (id ? queryClient.getQueryData(detailKey(id)) ?? null : null),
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

    return <Ctx.Provider value={value}>{children}</Ctx.Provider>;
  }

  function useHook(displayName) {
    const ctx = useContext(Ctx);
    if (!ctx) throw new Error(`${displayName ?? 'useCatalog'} must be used inside its provider`);
    return ctx;
  }

  return { Provider, useHook };
}

import { QueryClient } from '@tanstack/react-query';

/**
 * App-wide TanStack Query client.
 *
 * Defaults are tuned for the dejavu workload:
 *   - Catalog data (indicators / strategies / brokers / markets / timeframes)
 *     rarely changes during a session — long staleTime so refocusing the
 *     tab doesn't refetch.
 *   - The frontend is single-tab, single-window; we don't need refetch on
 *     window focus or reconnect for most queries.
 *   - Mutations don't retry — they should fail loudly through the toast
 *     stack rather than silently triple-fire.
 *
 * Per-query overrides go in the call site if a specific resource needs
 * different behavior (e.g. backtest history wants refetchOnMount).
 */
export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 5 * 60_000,       // 5 minutes
      gcTime:    30 * 60_000,      // 30 minutes — keep cached entries around
      refetchOnWindowFocus: false,
      refetchOnReconnect: false,
      retry: 1,
    },
    mutations: {
      retry: 0,
    },
  },
});

/** Stable query keys, kept in one place so refactors are findable. */
export const qk = {
  brokers:     () => ['brokers'],
  markets:     () => ['markets'],
  timeframes:  () => ['timeframes'],
  indicators:  () => ['indicators'],
  indicator:   (id) => ['indicator', id],
  strategies:  () => ['strategies'],
  strategy:    (id) => ['strategy', id],
  backtests:   () => ['backtests'],
  optimizations: () => ['optimizations'],
  walkforwards:  () => ['walkforwards'],
};

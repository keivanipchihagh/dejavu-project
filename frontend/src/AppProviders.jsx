import { QueryClientProvider } from '@tanstack/react-query';
import { queryClient } from './lib/queryClient';
import { ThemeProvider } from './context/ThemeContext';
import { ToastsProvider } from './context/ToastsContext';
import { MarketProvider } from './context/MarketContext';
import { AlertsProvider } from './context/AlertsContext';
import { IndicatorsCatalogProvider } from './context/IndicatorsCatalogContext';
import { IndicatorsProvider } from './context/IndicatorsContext';
import { IndicatorsModalProvider } from './context/IndicatorsModalContext';
import { StrategiesCatalogProvider } from './context/StrategiesCatalogContext';
import { StrategiesProvider } from './context/StrategiesContext';
import { StrategiesModalProvider } from './context/StrategiesModalContext';
import { BacktestsProvider } from './context/BacktestsContext';

/**
 * Composed in outside-in order. Adding a new provider is one line here
 * — keep alphabetized within their layer.
 *
 * Layer order (outer → inner) matters:
 *   1. QueryClientProvider     — server-state cache; must wrap anything that fetches
 *   2. ThemeProvider           — sets html data-theme; everything below reads vars
 *   3. ToastsProvider          — every other context can pushToast() on failure
 *   4. MarketProvider          — selection state + brokers/markets/timeframes (uses toasts)
 *   5. *CatalogProvider × 2    — indicator + strategy catalog caches
 *   6. AlertsProvider          — mock alert stream; pulls source lists from Market + StrategiesCatalog
 *   7. *Provider × 2           — applied indicator/strategy lists on the chart
 *   8. *ModalProvider × 2      — modal coordination (open/detail target)
 *   9. BacktestsProvider       — uses Toasts + Market for fallback display
 */
export default function AppProviders({ children }) {
  // Keep this list mechanical: one provider per element so additions
  // and removals are diff-friendly. The reduce() composes them right→left
  // so the first entry ends up outermost.
  const layers = [
    QueryClientProviderWithDefault,
    ThemeProvider,
    ToastsProvider,
    MarketProvider,
    IndicatorsCatalogProvider,
    StrategiesCatalogProvider,
    AlertsProvider,
    IndicatorsProvider,
    IndicatorsModalProvider,
    StrategiesProvider,
    StrategiesModalProvider,
    BacktestsProvider,
  ];

  return layers.reduceRight(
    (tree, Layer) => <Layer>{tree}</Layer>,
    children,
  );
}

// Tiny adapter so QueryClientProvider can be composed in the same shape
// as the others (it requires a `client` prop the others don't take).
function QueryClientProviderWithDefault({ children }) {
  return <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>;
}

import { MarketProvider } from './context/MarketContext';
import { AlertsProvider } from './context/AlertsContext';
import { IndicatorsCatalogProvider } from './context/IndicatorsCatalogContext';
import { IndicatorsProvider } from './context/IndicatorsContext';
import { IndicatorsModalProvider } from './context/IndicatorsModalContext';
import { StrategiesCatalogProvider } from './context/StrategiesCatalogContext';
import { StrategiesProvider } from './context/StrategiesContext';
import { StrategiesModalProvider } from './context/StrategiesModalContext';
import { BacktestsProvider } from './context/BacktestsContext';
import { OptimizationsProvider } from './context/OptimizationsContext';
import { WalkForwardsProvider } from './context/WalkForwardsContext';

/**
 * Domain providers — only mounted once the user is logged in (App.jsx
 * gates this on auth). Anything that fetches catalog data goes here so
 * we don't fire requests before the bearer token exists.
 *
 * The cross-cutting providers (QueryClient, Theme, Toasts, Auth) live
 * in App.jsx because they're needed by the landing page too.
 *
 * Layer order (outer → inner) matters:
 *   1. MarketProvider          — selection state + brokers/markets/timeframes (uses toasts)
 *   2. *CatalogProvider × 2    — indicator + strategy catalog caches
 *   3. AlertsProvider          — mock alert stream; pulls source lists from Market + StrategiesCatalog
 *   4. *Provider × 2           — applied indicator/strategy lists on the chart
 *   5. *ModalProvider × 2      — modal coordination (open/detail target)
 *   6. BacktestsProvider       — uses Market for catalog joins
 */
export default function AppProviders({ children }) {
  // Keep this list mechanical: one provider per element so additions
  // and removals are diff-friendly. The reduce() composes them right→left
  // so the first entry ends up outermost.
  const layers = [
    MarketProvider,
    IndicatorsCatalogProvider,
    StrategiesCatalogProvider,
    AlertsProvider,
    IndicatorsProvider,
    IndicatorsModalProvider,
    StrategiesProvider,
    StrategiesModalProvider,
    BacktestsProvider,
    OptimizationsProvider,
    WalkForwardsProvider,
  ];

  return layers.reduceRight(
    (tree, Layer) => <Layer>{tree}</Layer>,
    children,
  );
}

import { Route, Routes } from 'react-router-dom';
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
import AppLayout from './pages/AppLayout';
import NotFound from './pages/NotFound';
import { routes } from './routes';

export default function App() {
  return (
    <QueryClientProvider client={queryClient}>
      <ThemeProvider>
        <ToastsProvider>
          <MarketProvider>
            <AlertsProvider>
              <IndicatorsCatalogProvider>
                <IndicatorsProvider>
                  <IndicatorsModalProvider>
                    <StrategiesCatalogProvider>
                      <StrategiesProvider>
                        <StrategiesModalProvider>
                          <BacktestsProvider>
                            <Routes>
                              <Route element={<AppLayout />}>
                                {routes.map((r) => (
                                  <Route key={r.path} path={r.path} element={r.element} />
                                ))}
                                <Route path="*" element={<NotFound />} />
                              </Route>
                            </Routes>
                          </BacktestsProvider>
                        </StrategiesModalProvider>
                      </StrategiesProvider>
                    </StrategiesCatalogProvider>
                  </IndicatorsModalProvider>
                </IndicatorsProvider>
              </IndicatorsCatalogProvider>
            </AlertsProvider>
          </MarketProvider>
        </ToastsProvider>
      </ThemeProvider>
    </QueryClientProvider>
  );
}

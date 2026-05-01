import { createContext, useCallback, useContext, useMemo, useState } from 'react';

const StrategiesModalContext = createContext(null);

/**
 * Coordinator for the strategy catalog + detail modals (mirrors
 * IndicatorsModalContext). Detail modal stacks above the catalog.
 *
 * `detail` shape:
 *   { mode: 'add',  strategyId: string }
 *   { mode: 'edit', instance: AppliedStrategy }
 */
export function StrategiesModalProvider({ children }) {
  const [catalogOpen, setCatalogOpen] = useState(false);
  const [detail, setDetail] = useState(null);

  const openCatalog  = useCallback(() => setCatalogOpen(true), []);
  const closeCatalog = useCallback(() => setCatalogOpen(false), []);

  const openDetailForAdd  = useCallback((strategyId) => setDetail({ mode: 'add', strategyId }), []);
  const openDetailForEdit = useCallback((instance) => setDetail({ mode: 'edit', instance }), []);
  const closeDetail = useCallback(() => setDetail(null), []);

  const value = useMemo(
    () => ({ catalogOpen, detail, openCatalog, closeCatalog, openDetailForAdd, openDetailForEdit, closeDetail }),
    [catalogOpen, detail, openCatalog, closeCatalog, openDetailForAdd, openDetailForEdit, closeDetail],
  );

  return <StrategiesModalContext.Provider value={value}>{children}</StrategiesModalContext.Provider>;
}

export function useStrategiesModal() {
  const ctx = useContext(StrategiesModalContext);
  if (!ctx) throw new Error('useStrategiesModal must be used inside StrategiesModalProvider');
  return ctx;
}

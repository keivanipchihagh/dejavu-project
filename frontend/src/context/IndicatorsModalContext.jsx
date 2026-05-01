import { createContext, useCallback, useContext, useMemo, useState } from 'react';

const IndicatorsModalContext = createContext(null);

/**
 * Tiny coordinator for the two stacked modals (catalog + detail).
 *
 * `detail` shape:
 *   { mode: 'add',  indicatorId: string }
 *   { mode: 'edit', instance: AppliedIndicator }
 *
 * Stacking: when a detail modal is open and you close it, you fall back
 * to whatever catalog state was already there (open or not). No glitchy
 * un-mount/re-mount of the catalog.
 */
export function IndicatorsModalProvider({ children }) {
  const [catalogOpen, setCatalogOpen] = useState(false);
  const [detail, setDetail] = useState(null);

  const openCatalog  = useCallback(() => setCatalogOpen(true), []);
  const closeCatalog = useCallback(() => setCatalogOpen(false), []);

  const openDetailForAdd = useCallback((indicatorId) => {
    setDetail({ mode: 'add', indicatorId });
  }, []);

  const openDetailForEdit = useCallback((instance) => {
    setDetail({ mode: 'edit', instance });
  }, []);

  const closeDetail = useCallback(() => setDetail(null), []);

  const value = useMemo(
    () => ({
      catalogOpen,
      detail,
      openCatalog,
      closeCatalog,
      openDetailForAdd,
      openDetailForEdit,
      closeDetail,
    }),
    [catalogOpen, detail, openCatalog, closeCatalog, openDetailForAdd, openDetailForEdit, closeDetail],
  );

  return <IndicatorsModalContext.Provider value={value}>{children}</IndicatorsModalContext.Provider>;
}

export function useIndicatorsModal() {
  const ctx = useContext(IndicatorsModalContext);
  if (!ctx) throw new Error('useIndicatorsModal must be used inside IndicatorsModalProvider');
  return ctx;
}

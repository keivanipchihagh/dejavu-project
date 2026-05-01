import { createContext, useCallback, useContext, useMemo, useState } from 'react';
import { defaultIndicatorColor } from '../lib/indicatorDisplay';

const IndicatorsContext = createContext(null);

let nextInstanceId = 1;

/**
 * Tracks indicators currently applied to the chart. Each "applied"
 * record is an instance — you can apply two SMAs with different periods
 * and they live independently.
 *
 *   instance: { instanceId, indicatorId, params, color, visible }
 *
 * Definitions (description / parameter schema) live in the catalog
 * cache, not here — this layer just tracks what is on the chart.
 */
export function IndicatorsProvider({ children }) {
  const [applied, setApplied] = useState([]);

  const apply = useCallback((indicatorId, params) => {
    if (!indicatorId) return null;
    const inst = {
      instanceId: `ind-${nextInstanceId++}`,
      indicatorId,
      params: params ?? {},
      color: defaultIndicatorColor(indicatorId),
      visible: true,
    };
    setApplied((arr) => [...arr, inst]);
    return inst;
  }, []);

  const update = useCallback((instanceId, patch) => {
    setApplied((arr) =>
      arr.map((i) => (i.instanceId === instanceId ? { ...i, ...patch } : i)),
    );
  }, []);

  const remove = useCallback((instanceId) => {
    setApplied((arr) => arr.filter((i) => i.instanceId !== instanceId));
  }, []);

  const toggleVisibility = useCallback((instanceId) => {
    setApplied((arr) =>
      arr.map((i) =>
        i.instanceId === instanceId ? { ...i, visible: !i.visible } : i,
      ),
    );
  }, []);

  const value = useMemo(
    () => ({ applied, apply, update, remove, toggleVisibility }),
    [applied, apply, update, remove, toggleVisibility],
  );

  return <IndicatorsContext.Provider value={value}>{children}</IndicatorsContext.Provider>;
}

export function useIndicators() {
  const ctx = useContext(IndicatorsContext);
  if (!ctx) throw new Error('useIndicators must be used inside IndicatorsProvider');
  return ctx;
}

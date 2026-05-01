import { createContext, useCallback, useContext, useMemo, useState } from 'react';
import { defaultStrategyColor } from '../lib/indicatorDisplay';

const StrategiesContext = createContext(null);

let nextInstanceId = 1;

/**
 * Tracks strategies applied to the chart.
 *   instance: { instanceId, strategyId, params, color, visible }
 *
 * Strategy definitions live in the catalog cache; this layer just
 * tracks what's pinned to the chart.
 */
export function StrategiesProvider({ children }) {
  const [applied, setApplied] = useState([]);

  const apply = useCallback((strategyId, params) => {
    if (!strategyId) return null;
    const inst = {
      instanceId: `strat-${nextInstanceId++}`,
      strategyId,
      params: params ?? {},
      color: defaultStrategyColor(strategyId),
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

  const value = useMemo(
    () => ({ applied, apply, update, remove }),
    [applied, apply, update, remove],
  );

  return <StrategiesContext.Provider value={value}>{children}</StrategiesContext.Provider>;
}

export function useStrategies() {
  const ctx = useContext(StrategiesContext);
  if (!ctx) throw new Error('useStrategies must be used inside StrategiesProvider');
  return ctx;
}

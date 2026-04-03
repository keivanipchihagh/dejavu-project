import { useState } from "react";

export function useStrategyDrill(strategies) {
  const [viewStrategy, setViewStrategy] = useState(null);
  const openStrategy = (s) => setViewStrategy(strategies.find(x => x.id === s?.id) || s);
  const closeStrategy = () => setViewStrategy(null);
  return { viewStrategy, openStrategy, closeStrategy };
}

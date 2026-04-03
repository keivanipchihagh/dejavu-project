import { useState } from "react";
export function useSortable(defaultKey = null, defaultDir = "asc") {
  const [sortKey, setSortKey] = useState(defaultKey);
  const [sortDir, setSortDir] = useState(defaultDir);
  const toggleSort = (key) => {
    if (sortKey === key) setSortDir(d => d === "asc" ? "desc" : "asc");
    else { setSortKey(key); setSortDir("asc"); }
  };
  const sortItems = (items, accessor) => {
    if (!sortKey || !accessor) return items;
    const sorted = [...items].sort((a, b) => {
      const av = accessor(a, sortKey);
      const bv = accessor(b, sortKey);
      if (av == null && bv == null) return 0;
      if (av == null) return 1;
      if (bv == null) return -1;
      if (typeof av === "string") return av.localeCompare(bv);
      return av - bv;
    });
    return sortDir === "desc" ? sorted.reverse() : sorted;
  };
  return { sortKey, sortDir, toggleSort, sortItems };
}
export function useStrategyDrill(strategies) {
  const [viewStrategy, setViewStrategy] = useState(null);
  const openStrategy = (s) => setViewStrategy(strategies.find(x => x.id === s?.id) || s);
  const closeStrategy = () => setViewStrategy(null);
  return { viewStrategy, openStrategy, closeStrategy };
}

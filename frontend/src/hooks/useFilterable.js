import { useState, useMemo } from "react";
import { getUniqueCats, getUniqueTags, filterItems } from "../utils/filters.js";

/**
 * Shared filter state for catalog-style pages (indicators, strategies).
 * Manages search query, category, tag filters, and advanced filter panel visibility.
 */
export function useFilterable(items) {
  const [q, setQ] = useState("");
  const [cat, setCat] = useState("");
  const [tag, setTag] = useState("");
  const [showFilters, setShowFilters] = useState(false);

  const cats = useMemo(() => getUniqueCats(items), [items]);
  const tags = useMemo(() => getUniqueTags(items), [items]);
  const filtered = useMemo(() => filterItems(items, q, cat, tag), [items, q, cat, tag]);
  const activeCount = [cat, tag].filter(Boolean).length;
  const clearFilters = () => { setCat(""); setTag(""); };
  const toggleFilters = () => setShowFilters(v => !v);

  return {
    q, setQ,
    cat, setCat,
    tag, setTag,
    showFilters, toggleFilters,
    cats, tags, filtered,
    activeCount, clearFilters,
  };
}

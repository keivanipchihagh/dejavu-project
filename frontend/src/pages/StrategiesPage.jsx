import { useState, useMemo } from "react";
import { useSortable } from "../hooks/useSortable.js";
import { useFilterable } from "../hooks/useFilterable.js";
import { SortableTh } from "../components/table.jsx";
import { PageHeader, SearchFilterBar, FilterPanel } from "../components/layout.jsx";
import { ParamChips } from "../components/detail.jsx";
import { CategoryTagFilters } from "../components/form.jsx";
import { LoadingSpinner, FavButton } from "../components/shared.jsx";
import { StrategyDetailModal } from "./details/StrategyDetailModal.jsx";

export function StrategiesPage({ strategies, indicators, loading, favorites, onToggleFav }) {
  const [detailStrategy, setDetailStrategy] = useState(null);
  const {
    q, setQ, cat, setCat, tag, setTag,
    showFilters, toggleFilters, cats, tags, filtered,
    activeCount, clearFilters,
  } = useFilterable(strategies);
  const { sortKey, sortDir, toggleSort, sortItems } = useSortable("name", "asc");
  const sorted = useMemo(() => sortItems(filtered, (item, key) => {
    if (key === "name") return item.name;
    if (key === "acronym") return item.acronym;
    if (key === "category") return item.category;
    return null;
  }), [filtered, sortKey, sortDir]);

  if (loading) return <LoadingSpinner />;
  return (
    <div>
      <PageHeader title="Strategies" count={filtered.length} total={strategies.length} label="strategies" />
      <SearchFilterBar search={q} onSearch={setQ} placeholder="Search strategies..." showAdvanced={showFilters} onToggleAdvanced={toggleFilters} activeCount={activeCount}>
        <FilterPanel activeCount={activeCount} onClear={clearFilters}>
          <CategoryTagFilters cat={cat} setCat={setCat} tag={tag} setTag={setTag} cats={cats} tags={tags} />
        </FilterPanel>
      </SearchFilterBar>
      {filtered.length === 0 ? <div className="no-results">No strategies match your filters.</div> : (
        <div className="table-container"><table><thead><tr><th style={{width:36}}></th><SortableTh sortKey="name" currentKey={sortKey} currentDir={sortDir} onSort={toggleSort}>Strategy</SortableTh><SortableTh sortKey="acronym" currentKey={sortKey} currentDir={sortDir} onSort={toggleSort}>Acronym</SortableTh><SortableTh sortKey="category" currentKey={sortKey} currentDir={sortDir} onSort={toggleSort}>Category</SortableTh><th>Parameters</th></tr></thead><tbody>
          {sorted.map(s => (
            <tr key={s.id} style={{ cursor: "pointer" }} onClick={() => setDetailStrategy(s)}>
              <td><FavButton id={s.id} favorites={favorites} onToggle={onToggleFav} /></td>
              <td><div style={{ fontWeight: 500, color: "var(--t1)" }}>{s.name}</div><div style={{ fontSize: 11, color: "var(--t3)", marginTop: 2, maxWidth: 280, overflow: "hidden", textOverflow: "ellipsis", whiteSpace: "nowrap" }}>{s.description}</div></td>
              <td><span className="mono">{s.acronym}</span></td>
              <td><span className="tag">{s.category}</span></td>
              <td><ParamChips parameters={s.parameters} /></td>
            </tr>
          ))}
        </tbody></table></div>
      )}
      <StrategyDetailModal strategy={detailStrategy} open={!!detailStrategy} onClose={() => setDetailStrategy(null)} indicators={indicators} />
    </div>
  );
}

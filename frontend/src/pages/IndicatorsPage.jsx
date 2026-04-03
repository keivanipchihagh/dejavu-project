import { useState, useMemo } from "react";
import { useSortable } from "../hooks/useSortable.js";
import { useFilterable } from "../hooks/useFilterable.js";
import { SortableTh } from "../components/table.jsx";
import { PageHeader, SearchFilterBar, FilterPanel } from "../components/layout.jsx";
import { ParamChips } from "../components/detail.jsx";
import { CategoryTagFilters } from "../components/form.jsx";
import { LoadingSpinner, FavButton } from "../components/shared.jsx";
import { IndicatorDetailModal } from "./details/IndicatorDetailModal.jsx";

export function IndicatorsPage({ indicators, loading, favorites, onToggleFav }) {
  const [detail, setDetail] = useState(null);
  const {
    q, setQ, cat, setCat, tag, setTag,
    showFilters, toggleFilters, cats, tags, filtered,
    activeCount, clearFilters,
  } = useFilterable(indicators);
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
      <PageHeader title="Indicators" count={filtered.length} total={indicators.length} label="indicators" />
      <SearchFilterBar search={q} onSearch={setQ} placeholder="Search indicators..." showAdvanced={showFilters} onToggleAdvanced={toggleFilters} activeCount={activeCount}>
        <FilterPanel activeCount={activeCount} onClear={clearFilters}>
          <CategoryTagFilters cat={cat} setCat={setCat} tag={tag} setTag={setTag} cats={cats} tags={tags} />
        </FilterPanel>
      </SearchFilterBar>
      {filtered.length === 0 ? <div className="no-results">No indicators match your filters.</div> : (
        <div className="table-container"><table><thead><tr><th style={{width:36}}></th><SortableTh sortKey="name" currentKey={sortKey} currentDir={sortDir} onSort={toggleSort}>Indicator</SortableTh><SortableTh sortKey="acronym" currentKey={sortKey} currentDir={sortDir} onSort={toggleSort}>Acronym</SortableTh><SortableTh sortKey="category" currentKey={sortKey} currentDir={sortDir} onSort={toggleSort}>Category</SortableTh><th>Parameters</th></tr></thead><tbody>
          {sorted.map(ind => (
            <tr key={ind.id} style={{ cursor: "pointer" }} onClick={() => setDetail(ind)}>
              <td><FavButton id={ind.id} favorites={favorites} onToggle={onToggleFav} /></td>
              <td><div style={{ fontWeight: 500, color: "var(--t1)" }}>{ind.name}</div><div style={{ fontSize: 11, color: "var(--t3)", marginTop: 2, maxWidth: 280, overflow: "hidden", textOverflow: "ellipsis", whiteSpace: "nowrap" }}>{ind.description}</div></td>
              <td><span className="mono">{ind.acronym}</span></td>
              <td><span className="tag">{ind.category}</span></td>
              <td><ParamChips parameters={ind.parameters} /></td>
            </tr>
          ))}
        </tbody></table></div>
      )}
      <IndicatorDetailModal ind={detail} open={!!detail} onClose={() => setDetail(null)} />
    </div>
  );
}

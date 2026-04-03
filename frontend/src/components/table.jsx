import { useState } from "react";
import { I } from "../constants.jsx";

export function SortableTh({ children, sortKey, currentKey, currentDir, onSort, style }) {
  const isActive = currentKey === sortKey;
  return (
    <th className={`sortable ${isActive ? "sort-active" : ""}`} onClick={() => onSort(sortKey)} style={style}>
      {children}
      <span className="sort-indicator">{isActive ? (currentDir === "asc" ? I.sortAsc : I.sortDesc) : I.sortAsc}</span>
    </th>
  );
}

export function ExportDropdown() {
  const [open, setOpen] = useState(false);
  return (
    <div className="export-wrapper" onClick={e => e.stopPropagation()}>
      <button className="btn btn-sm btn-ghost" onClick={() => setOpen(!open)} title="Export">{I.download}</button>
      {open && (
        <>
          <div style={{ position: "fixed", inset: 0, zIndex: 99 }} onClick={() => setOpen(false)} />
          <div className="export-dropdown">
            <button className="dropdown-item" onClick={() => setOpen(false)}>
              <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round"><path d="M14 2H6a2 2 0 00-2 2v16a2 2 0 002 2h12a2 2 0 002-2V8z" /><polyline points="14 2 14 8 20 8" /></svg>
              <span>CSV</span>
            </button>
            <button className="dropdown-item" onClick={() => setOpen(false)}>
              <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round"><path d="M14 2H6a2 2 0 00-2 2v16a2 2 0 002 2h12a2 2 0 002-2V8z" /><polyline points="14 2 14 8 20 8" /></svg>
              <span>JSON</span>
            </button>
          </div>
        </>
      )}
    </div>
  );
}

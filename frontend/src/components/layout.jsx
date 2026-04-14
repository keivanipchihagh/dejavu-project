import { I } from "../constants.jsx";
import { BackButton } from "./shared.jsx";

export function Modal({ open, onClose, title, children, footer, className = "" }) {
  if (!open) return null;
  return (
    <div className="modal-overlay" onClick={onClose}>
      <div className={`modal ${className}`} onClick={e => e.stopPropagation()}>
        <div className="modal-header">{typeof title === "string" ? <h3>{title}</h3> : title}<button className="modal-close" onClick={onClose}>{I.close}</button></div>
        <div className="modal-body">{children}</div>
        {footer && <div className="modal-footer">{footer}</div>}
      </div>
    </div>
  );
}

export function SearchFilterBar({ search, onSearch, placeholder, children, showAdvanced, onToggleAdvanced, activeCount }) {
  return (
    <div>
      <div className="toolbar">
        <div className="search-box">{I.search}<input type="text" placeholder={placeholder} value={search} onChange={e => onSearch(e.target.value)} /></div>
        <button className={`btn btn-sm ${showAdvanced ? "btn-primary" : ""}`} onClick={onToggleAdvanced} style={{ whiteSpace: "nowrap" }}>
          <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round"><line x1="4" y1="6" x2="20" y2="6" /><line x1="8" y1="12" x2="20" y2="12" /><line x1="12" y1="18" x2="20" y2="18" /><circle cx="6" cy="12" r="2" fill="currentColor" /><circle cx="10" cy="18" r="2" fill="currentColor" /></svg>
          Filters{activeCount > 0 ? ` (${activeCount})` : ""}
        </button>
      </div>
      {showAdvanced && children}
    </div>
  );
}

export function FilterPanel({ activeCount, onClear, children }) {
  return (
    <div style={{ background: "var(--bg1)", border: "1px solid var(--brd2)", borderRadius: "var(--rl)", padding: 16, marginBottom: 16 }}>
      <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: 12 }}>
        <span className="section-label" style={{ marginBottom: 0 }}>Filters</span>
        {activeCount > 0 && <button className="btn btn-sm btn-ghost" onClick={onClear} style={{ color: "var(--red)", fontSize: 11 }}>Clear all</button>}
      </div>
      {children}
    </div>
  );
}

export function DrillOverlay({ open, onClose, title, children, drillBt, drillTitle, onBack, drillContent }) {
  if (!open) return null;
  return (
    <div className="modal-overlay" onClick={onClose}>
      <div className="modal modal-lg" onClick={e => e.stopPropagation()} style={{ animation: "none" }}>
        {drillBt ? (
          <>
            <div className="modal-header">
              <div style={{ display: "flex", alignItems: "center", gap: 8 }}>
                <BackButton onClick={onBack} />
                <h3>{drillTitle}</h3>
              </div>
              <button className="modal-close" onClick={onClose}>{I.close}</button>
            </div>
            <div className="modal-body">{drillContent}</div>
          </>
        ) : (
          <>
            <div className="modal-header">{typeof title === "string" ? <h3>{title}</h3> : title}<button className="modal-close" onClick={onClose}>{I.close}</button></div>
            <div className="modal-body">{children}</div>
          </>
        )}
      </div>
    </div>
  );
}

export function PageHeader({ title, count, total, label, action }) {
  return (
    <>
      {action ? (
        <div style={{ display: "flex", justifyContent: "space-between", alignItems: "flex-start", marginBottom: 2 }}>
          <div className="page-title">{title}</div>
          {action}
        </div>
      ) : (
        <div className="page-title">{title}</div>
      )}
      <div className="page-count">{count} of {total} {label}</div>
    </>
  );
}

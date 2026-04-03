import { I, backIcon } from "../constants.jsx";

export function LoadingSpinner() {
  return <div className="loading"><div className="spinner" /> Loading...</div>;
}

export function BackButton({ onClick }) {
  return <button className="btn btn-sm btn-ghost" onClick={onClick} style={{ padding: "4px 8px" }}>{backIcon} Back</button>;
}

export function FavButton({ id, favorites, onToggle }) {
  return (
    <button className="fav-btn" onClick={e => { e.stopPropagation(); onToggle(id); }}>
      {favorites.has(id) ? I.starOn : I.starOff}
    </button>
  );
}

export function StrategyLink({ strategy, onViewStrategy }) {
  const name = strategy?.name || "Unknown Strategy";
  if (!onViewStrategy) return <span className="tag tag-acc">{name}</span>;
  return <button className="tag tag-acc" style={{ cursor: "pointer", border: "none", fontFamily: "var(--sans)", textDecoration: "underline", textUnderlineOffset: 2 }} onClick={() => onViewStrategy(strategy)}>{name}</button>;
}

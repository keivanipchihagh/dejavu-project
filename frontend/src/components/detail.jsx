import ReactMarkdown from "react-markdown";
import { PARAM_TYPE_LABELS } from "../constants.jsx";

export function DetailTagRow({ children }) {
  return <div style={{ display: "flex", gap: 12, marginBottom: 16, flexWrap: "wrap" }}>{children}</div>;
}

export function MetricsGrid({ metrics }) {
  return <div className="metrics-grid">{metrics.map((met, i) => <div key={i} className="metric-card"><div className="metric-label">{met.label}</div><div className={`metric-value ${met.cls}`}>{met.value}</div></div>)}</div>;
}

export function EntityHeader({ acronym, description, category, tags }) {
  return (
    <>
      <div className="detail-acronym">{acronym}</div>
      <div className="detail-description"><ReactMarkdown>{description}</ReactMarkdown></div>
      {tags?.length > 0 && (
        <div className="detail-section">
          <div className="detail-section-title">Tags</div>
          <div className="detail-tags">
            <span className="tag">{category}</span>
            {tags.map(t => <span key={t} className="tag">{t}</span>)}
          </div>
        </div>
      )}
    </>
  );
}

function paramDefault(p) {
  return p.defaultInt ?? p.defaultFloat ?? p.defaultBool ?? p.defaultString ?? "—";
}

export function ParamMeta({ param }) {
  const typeLabel = PARAM_TYPE_LABELS[param.type];
  return (
    <div className="detail-param-meta">
      {typeLabel && <span className="param-meta-type">{typeLabel}</span>}
      {param.numeric && <span className="param-meta-range">{param.numeric.min}–{param.numeric.max}</span>}
      {param.numeric?.step != null && <span className="param-meta-step">step {param.numeric.step}</span>}
    </div>
  );
}

export function ParamList({ parameters }) {
  if (!parameters?.length) return null;
  return (
    <div className="detail-section">
      <div className="detail-section-title">Parameters</div>
      {parameters.map(p => (
        <div key={p.name} className="detail-param-row">
          <div>
            <div className="detail-param-name">{p.name}</div>
            <ParamMeta param={p} />
          </div>
          <div className="detail-param-meta">default: {paramDefault(p)}</div>
        </div>
      ))}
    </div>
  );
}

export function ParamChips({ parameters, showDefaults }) {
  return (
    <div className="params-inline">
      {parameters?.map(p => (
        <span key={p.name} className="param-chip">{showDefaults ? `${p.name}: ${p.defaultInt ?? p.defaultFloat ?? "—"}` : p.name}</span>
      ))}
    </div>
  );
}

import { Modal } from "../../components/layout.jsx";
import { EntityHeader, ParamList } from "../../components/detail.jsx";
import { BackButton } from "../../components/shared.jsx";

export function StrategyDetailModal({ strategy, open, onClose, indicators, onBack }) {
  if (!strategy) return null;
  const ind = indicators?.find(i => i.id === strategy.indicator?.id);
  const titleContent = onBack ? (
    <div style={{ display: "flex", alignItems: "center", gap: 8 }}>
      <BackButton onClick={onBack} />
      <span>{strategy.name}</span>
    </div>
  ) : strategy.name;
  return (
    <Modal open={open} onClose={onBack || onClose} title={titleContent} className="modal-md">
      <EntityHeader acronym={strategy.acronym} description={strategy.description} category={strategy.category} tags={strategy.tags} />
      {ind && (
        <div className="detail-section">
          <div className="detail-section-title">Indicator</div>
          <div className="detail-param-row">
            <div>
              <div className="detail-param-name">{ind.name}</div>
              <div className="detail-param-meta">{ind.acronym} · {ind.category}</div>
            </div>
          </div>
        </div>
      )}
      <ParamList parameters={strategy.parameters} />
    </Modal>
  );
}

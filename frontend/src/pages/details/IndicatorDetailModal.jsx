import { Modal } from "../../components/layout.jsx";
import { EntityHeader, ParamList } from "../../components/detail.jsx";

export function IndicatorDetailModal({ ind, open, onClose }) {
  if (!ind) return null;
  return (
    <Modal open={open} onClose={onClose} title={ind.name} className="modal-md">
      <EntityHeader acronym={ind.acronym} description={ind.description} category={ind.category} tags={ind.tags} />
      <ParamList parameters={ind.parameters} />
    </Modal>
  );
}

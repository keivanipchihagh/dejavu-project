import { IndicatorIcon, ChevronDownIcon } from '../../icons';
import { useIndicatorsModal } from '../../context/IndicatorsModalContext';
import { useIndicators } from '../../context/IndicatorsContext';
import styles from './IndicatorsButton.module.css';

export default function IndicatorsButton() {
  const { openCatalog } = useIndicatorsModal();
  const { applied } = useIndicators();

  return (
    <button
      className={styles.btn}
      onClick={openCatalog}
      aria-label="Open indicators"
    >
      <IndicatorIcon size={14} />
      <span className={styles.label}>Indicators</span>
      {applied.length > 0 && (
        <span className={styles.count}>{applied.length}</span>
      )}
      <ChevronDownIcon size={11} className={styles.chevron} />
    </button>
  );
}

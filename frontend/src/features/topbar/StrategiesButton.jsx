import { StrategyIcon, ChevronDownIcon } from '../../icons';
import { useStrategiesModal } from '../../context/StrategiesModalContext';
import { useStrategies } from '../../context/StrategiesContext';
import styles from './IndicatorsButton.module.css';   // shares look with IndicatorsButton

export default function StrategiesButton() {
  const { openCatalog } = useStrategiesModal();
  const { applied } = useStrategies();

  return (
    <button
      className={styles.btn}
      onClick={openCatalog}
      aria-label="Open strategies"
    >
      <StrategyIcon size={14} />
      <span className={styles.label}>Strategies</span>
      {applied.length > 0 && (
        <span className={styles.count}>{applied.length}</span>
      )}
      <ChevronDownIcon size={11} className={styles.chevron} />
    </button>
  );
}

import Chart from '../../features/chart/Chart';
import { useIndicatorsModal } from '../../context/IndicatorsModalContext';
import { useStrategiesModal } from '../../context/StrategiesModalContext';
import styles from './Dashboard.module.css';

export default function Dashboard() {
  const { openDetailForEdit: editIndicator } = useIndicatorsModal();
  const { openDetailForEdit: editStrategy } = useStrategiesModal();

  return (
    <div className={styles.page}>
      <Chart
        onEditIndicator={editIndicator}
        onEditStrategy={editStrategy}
      />
    </div>
  );
}

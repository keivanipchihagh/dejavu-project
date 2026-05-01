import { Outlet } from 'react-router-dom';
import Topbar from '../features/topbar/Topbar';
import Sidebar from '../features/sidebar/Sidebar';
import AlertsStack from '../features/alerts/AlertsStack';
import IndicatorsCatalogModal from '../features/indicators/IndicatorsCatalogModal';
import IndicatorDetailModal from '../features/indicators/IndicatorDetailModal';
import StrategiesCatalogModal from '../features/strategies/StrategiesCatalogModal';
import StrategyDetailModal from '../features/strategies/StrategyDetailModal';
import Workbench from '../features/workbench/Workbench';
import ToastsStack from '../features/toasts/ToastsStack';
import styles from './AppLayout.module.css';

/**
 * Persistent app frame: topbar across the full width, sidebar rail on the
 * left, and a single page slot on the right. The alerts stack and the
 * indicator/strategy modals float above everything and are mounted once
 * so they survive route changes.
 *
 * Each modal pair stacks: detail modal renders on top of the matching
 * catalog when both are open.
 */
export default function AppLayout() {
  return (
    <div className={styles.shell}>
      <Topbar />
      <div className={styles.body}>
        <Sidebar />
        <main className={styles.main}>
          <div className={styles.outletSlot}>
            <Outlet />
          </div>
          <Workbench />
        </main>
      </div>
      <AlertsStack />
      <ToastsStack />
      <IndicatorsCatalogModal />
      <IndicatorDetailModal />
      <StrategiesCatalogModal />
      <StrategyDetailModal />
    </div>
  );
}

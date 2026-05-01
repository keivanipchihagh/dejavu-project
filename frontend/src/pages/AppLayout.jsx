import { Outlet } from 'react-router-dom';
import Topbar from '../features/topbar/Topbar';
import Sidebar from '../features/sidebar/Sidebar';
import Workbench from '../features/workbench/Workbench';
import AppOverlays from './AppOverlays';
import styles from './AppLayout.module.css';

/**
 * Persistent app frame: topbar across the full width, sidebar rail on
 * the left, page slot + bottom workbench on the right. Floating things
 * (alerts, toasts, modals) live in <AppOverlays />.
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
      <AppOverlays />
    </div>
  );
}

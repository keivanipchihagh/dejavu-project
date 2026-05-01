import AlertsStack from '../features/alerts/AlertsStack';
import IndicatorsCatalogModal from '../features/indicators/IndicatorsCatalogModal';
import IndicatorDetailModal from '../features/indicators/IndicatorDetailModal';
import StrategiesCatalogModal from '../features/strategies/StrategiesCatalogModal';
import StrategyDetailModal from '../features/strategies/StrategyDetailModal';

/**
 * One-stop registry for everything that floats above the app frame:
 * the alert stack + globally-mounted modals. ToastsStack lives at the
 * top of App.jsx so the landing page can also surface error toasts.
 *
 * AppLayout mounts this once. Modals coordinate via their *ModalContext;
 * stacks own their own visibility. Add new floaters here, not in
 * AppLayout itself.
 */
export default function AppOverlays() {
  return (
    <>
      <AlertsStack />
      <IndicatorsCatalogModal />
      <IndicatorDetailModal />
      <StrategiesCatalogModal />
      <StrategyDetailModal />
    </>
  );
}

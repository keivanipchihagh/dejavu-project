import AlertsStack from '../features/alerts/AlertsStack';
import ToastsStack from '../features/toasts/ToastsStack';
import IndicatorsCatalogModal from '../features/indicators/IndicatorsCatalogModal';
import IndicatorDetailModal from '../features/indicators/IndicatorDetailModal';
import StrategiesCatalogModal from '../features/strategies/StrategiesCatalogModal';
import StrategyDetailModal from '../features/strategies/StrategyDetailModal';

/**
 * One-stop registry for everything that floats above the app frame:
 * notification stacks + globally-mounted modals.
 *
 * AppLayout mounts this once. Modals coordinate via their *ModalContext;
 * stacks own their own visibility. Add new floaters here, not in
 * AppLayout itself.
 */
export default function AppOverlays() {
  return (
    <>
      <AlertsStack />
      <ToastsStack />
      <IndicatorsCatalogModal />
      <IndicatorDetailModal />
      <StrategiesCatalogModal />
      <StrategyDetailModal />
    </>
  );
}

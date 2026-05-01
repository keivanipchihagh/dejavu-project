import { Link } from 'react-router-dom';
import { Logo } from '../../icons';
import BrokerSymbolSwitcher from './BrokerSymbolSwitcher';
import TimeframeSwitcher from './TimeframeSwitcher';
import PriceDisplay from './PriceDisplay';
import IndicatorsButton from './IndicatorsButton';
import StrategiesButton from './StrategiesButton';
import AlertsBell from './AlertsBell';
import ThemeToggle from './ThemeToggle';
import AccountMenu from './AccountMenu';
import styles from './Topbar.module.css';

export default function Topbar() {
  return (
    <header className={styles.topbar}>
      <div className={styles.left}>
        <Link to="/" className={styles.brand} aria-label="Déjàvu home">
          <Logo size={22} />
          <div className={styles.brandText}>
            <span className={styles.wordmark}>Déjàvu</span>
            <span className={styles.tagline}>autonomous trading console</span>
          </div>
        </Link>

        <span className={styles.divider} />

        <BrokerSymbolSwitcher />
        <TimeframeSwitcher />
        <PriceDisplay />

        <span className={styles.divider} />

        <IndicatorsButton />
        <StrategiesButton />
      </div>

      <div className={styles.right}>
        <AlertsBell />
        <ThemeToggle />
        <AccountMenu />
      </div>
    </header>
  );
}

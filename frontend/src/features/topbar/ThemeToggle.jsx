import { useTheme } from '../../context/ThemeContext';
import { SunIcon, MoonIcon } from '../../icons';
import Tooltip from '../../components/Tooltip/Tooltip';
import styles from './ThemeToggle.module.css';

export default function ThemeToggle() {
  const { theme, toggle } = useTheme();
  const isDark = theme === 'dark';
  return (
    <Tooltip label={isDark ? 'Light theme' : 'Dark theme'} placement="bottom">
      <button
        onClick={toggle}
        className={styles.btn}
        aria-label="Toggle theme"
      >
        <span className={styles.iconWrap}>
          <span className={styles.iconSlot} data-active={isDark}><MoonIcon size={16} /></span>
          <span className={styles.iconSlot} data-active={!isDark}><SunIcon size={16} /></span>
        </span>
      </button>
    </Tooltip>
  );
}

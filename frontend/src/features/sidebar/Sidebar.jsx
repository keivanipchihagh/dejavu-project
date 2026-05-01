import { NavLink, useMatch } from 'react-router-dom';
import Tooltip from '../../components/Tooltip/Tooltip';
import { routes } from '../../routes';
import { cx } from '../../lib/classNames';
import styles from './Sidebar.module.css';

export default function Sidebar() {
  const navItems = routes.filter((r) => r.nav);

  return (
    <nav className={styles.rail} aria-label="Primary navigation">
      <ul className={styles.list}>
        {navItems.map((item) => (
          <SidebarItem key={item.path} item={item} />
        ))}
      </ul>
    </nav>
  );
}

// The tooltip on the active item is suppressed — the highlighted state
// already says what page you're on, and re-showing the label feels
// like noise.
function SidebarItem({ item }) {
  const Ico = item.icon;
  const match = useMatch({ path: item.path, end: !!item.end });
  const tooltipLabel = match ? null : item.label;

  return (
    <li>
      <Tooltip label={tooltipLabel} placement="right">
        <NavLink
          to={item.path}
          end={item.end}
          className={({ isActive }) =>
            cx(styles.link, isActive && styles.linkActive)
          }
          aria-label={item.label}
          onClick={(e) => e.currentTarget.blur()}
        >
          <span className={styles.indicator} aria-hidden="true" />
          <Ico size={18} />
        </NavLink>
      </Tooltip>
    </li>
  );
}

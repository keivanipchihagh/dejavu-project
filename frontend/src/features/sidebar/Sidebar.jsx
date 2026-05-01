import { NavLink } from 'react-router-dom';
import Tooltip from '../../components/Tooltip/Tooltip';
import { routes } from '../../routes';
import { cx } from '../../lib/classNames';
import styles from './Sidebar.module.css';

export default function Sidebar() {
  const navItems = routes.filter((r) => r.nav);

  return (
    <nav className={styles.rail} aria-label="Primary navigation">
      <ul className={styles.list}>
        {navItems.map((item) => {
          const Ico = item.icon;
          return (
            <li key={item.path}>
              <Tooltip label={item.label} placement="right">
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
        })}
      </ul>
    </nav>
  );
}

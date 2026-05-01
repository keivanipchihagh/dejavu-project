import Dropdown from '../../components/Dropdown/Dropdown';
import {
  UserIcon,
  CreditCardIcon,
  SettingsIcon,
  BookIcon,
  HelpIcon,
  LogoutIcon,
} from '../../icons';
import { useAuth } from '../../context/AuthContext';
import styles from './AccountMenu.module.css';

const NEUTRAL_SECTIONS = [
  [
    { id: 'account',  label: 'Account',         icon: UserIcon },
    { id: 'billing',  label: 'Billing & Plan',  icon: CreditCardIcon },
    { id: 'settings', label: 'Settings',        icon: SettingsIcon },
  ],
  [
    { id: 'docs', label: 'Documentation', icon: BookIcon },
    { id: 'help', label: 'Help & Support', icon: HelpIcon },
  ],
];

function initials(first, last) {
  return `${first?.[0] ?? ''}${last?.[0] ?? ''}`.toUpperCase();
}

export default function AccountMenu() {
  const { user, logout } = useAuth();
  const display = user ?? { firstName: '?', lastName: '', email: '' };
  return (
    <Dropdown
      align="right"
      width={240}
      renderTrigger={({ open, toggle, ref }) => (
        <button
          ref={ref}
          onClick={toggle}
          className={styles.trigger}
          aria-label="Account"
          aria-expanded={open}
        >
          <span className={styles.avatar}>{initials(display.firstName, display.lastName)}</span>
        </button>
      )}
    >
      {(close) => (
        <div className={styles.menu}>
          <div className={styles.profile}>
            <span className={styles.profileAvatar}>
              {initials(display.firstName, display.lastName)}
            </span>
            <div className={styles.profileMeta}>
              <span className={styles.profileName}>{display.firstName} {display.lastName}</span>
              <span className={styles.profileEmail}>{display.email}</span>
            </div>
          </div>

          {NEUTRAL_SECTIONS.map((section, i) => (
            <div key={i} className={styles.section}>
              {section.map((item) => {
                const Ico = item.icon;
                return (
                  <button
                    key={item.id}
                    className={styles.row}
                    onClick={close}
                  >
                    <Ico size={14} className={styles.rowIcon} />
                    <span>{item.label}</span>
                  </button>
                );
              })}
            </div>
          ))}

          <div className={styles.section}>
            <button
              className={`${styles.row} ${styles.rowDestructive}`}
              onClick={() => { logout(); close(); }}
            >
              <LogoutIcon size={14} className={styles.rowIcon} />
              <span>Logout</span>
            </button>
          </div>
        </div>
      )}
    </Dropdown>
  );
}

import Dropdown from '../../components/Dropdown/Dropdown';
import {
  UserIcon,
  CreditCardIcon,
  SettingsIcon,
  BookIcon,
  HelpIcon,
  LogoutIcon,
} from '../../icons';
import { USER } from '../../mocks/strategies';
import styles from './AccountMenu.module.css';

const SECTIONS = [
  [
    { id: 'account',  label: 'Account',         icon: UserIcon },
    { id: 'billing',  label: 'Billing & Plan',  icon: CreditCardIcon },
    { id: 'settings', label: 'Settings',        icon: SettingsIcon },
  ],
  [
    { id: 'docs', label: 'Documentation', icon: BookIcon },
    { id: 'help', label: 'Help & Support', icon: HelpIcon },
  ],
  [
    { id: 'logout', label: 'Logout', icon: LogoutIcon, destructive: true },
  ],
];

function initials(first, last) {
  return `${first?.[0] ?? ''}${last?.[0] ?? ''}`.toUpperCase();
}

export default function AccountMenu() {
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
          <span className={styles.avatar}>{initials(USER.firstName, USER.lastName)}</span>
        </button>
      )}
    >
      {(close) => (
        <div className={styles.menu}>
          <div className={styles.profile}>
            <span className={styles.profileAvatar}>
              {initials(USER.firstName, USER.lastName)}
            </span>
            <div className={styles.profileMeta}>
              <span className={styles.profileName}>{USER.firstName} {USER.lastName}</span>
              <span className={styles.profileEmail}>{USER.email}</span>
            </div>
          </div>

          {SECTIONS.map((section, i) => (
            <div key={i} className={styles.section}>
              {section.map((item) => {
                const Ico = item.icon;
                return (
                  <button
                    key={item.id}
                    className={`${styles.row} ${item.destructive ? styles.rowDestructive : ''}`}
                    onClick={close}
                  >
                    <Ico size={14} className={styles.rowIcon} />
                    <span>{item.label}</span>
                  </button>
                );
              })}
            </div>
          ))}
        </div>
      )}
    </Dropdown>
  );
}

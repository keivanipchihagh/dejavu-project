import { useEffect, useRef, useState } from 'react';
import { ChevronDownIcon } from '../../icons';
import { cx } from '../../lib/classNames';
import BacktestTab from './BacktestTab';
import OptimizationTab from './OptimizationTab';
import styles from './Workbench.module.css';

const TABS = [
  { id: 'backtest',     label: 'Backtest' },
  { id: 'optimization', label: 'Optimization' },
  { id: 'walk-forward', label: 'Walk-Forward' },
  { id: 'simulation',   label: 'Simulation' },
];

const COLLAPSED_H = 36;
const DEFAULT_OPEN_H = 320;
const MIN_OPEN_H = 220;
const MAX_OPEN_H = 720;

/**
 * Bottom workbench: collapsed by default. Click the title bar (or a tab)
 * to expand. The whole panel is resizable via the top edge.
 *
 * Only the Backtest tab has a body for now — Walk-Forward and Simulation
 * are placeholders.
 */
export default function Workbench() {
  const [open, setOpen] = useState(false);
  const [activeTab, setActiveTab] = useState('backtest');
  const [height, setHeight] = useState(DEFAULT_OPEN_H);

  const panelHeight = open ? height : COLLAPSED_H;

  // --- Resize via drag on the top edge ---
  const dragRef = useRef(null);
  useEffect(() => {
    const onMove = (e) => {
      const d = dragRef.current;
      if (!d) return;
      const dy = d.startY - e.clientY;
      const next = Math.min(MAX_OPEN_H, Math.max(MIN_OPEN_H, d.startH + dy));
      setHeight(next);
    };
    const onUp = () => {
      if (!dragRef.current) return;
      dragRef.current = null;
      document.body.style.cursor = '';
      document.body.style.userSelect = '';
    };
    window.addEventListener('mousemove', onMove);
    window.addEventListener('mouseup', onUp);
    return () => {
      window.removeEventListener('mousemove', onMove);
      window.removeEventListener('mouseup', onUp);
    };
  }, []);

  const startResize = (e) => {
    if (!open) return;
    e.preventDefault();
    dragRef.current = { startY: e.clientY, startH: height };
    document.body.style.cursor = 'ns-resize';
    document.body.style.userSelect = 'none';
  };

  const onTabClick = (id) => {
    setActiveTab(id);
    if (!open) setOpen(true);
  };

  return (
    <section
      className={cx(styles.panel, !open && styles.panelClosed)}
      style={{ height: panelHeight }}
      aria-expanded={open}
    >
      {open && <div className={styles.resizeHandle} onMouseDown={startResize} />}

      <header className={styles.bar}>
        <ul className={styles.tabs}>
          {TABS.map((t) => (
            <li key={t.id}>
              <button
                className={cx(styles.tab, activeTab === t.id && open && styles.tabActive)}
                onClick={() => onTabClick(t.id)}
              >
                {t.label}
              </button>
            </li>
          ))}
        </ul>

        <button
          className={styles.toggle}
          onClick={() => setOpen((o) => !o)}
          aria-label={open ? 'Minimize' : 'Expand'}
        >
          <ChevronDownIcon
            size={14}
            style={{ transform: open ? 'rotate(0deg)' : 'rotate(180deg)' }}
          />
        </button>
      </header>

      {open && (
        <div className={styles.body}>
          {activeTab === 'backtest' && <BacktestTab />}
          {activeTab === 'optimization' && <OptimizationTab />}
          {activeTab === 'walk-forward' && <PlaceholderTab name="Walk-Forward" />}
          {activeTab === 'simulation' && <PlaceholderTab name="Simulation" />}
        </div>
      )}
    </section>
  );
}

function PlaceholderTab({ name }) {
  return (
    <div className={styles.placeholder}>
      {name} — coming soon.
    </div>
  );
}

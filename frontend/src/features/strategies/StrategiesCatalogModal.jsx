import { useEffect, useMemo, useState } from 'react';
import Modal from '../../components/Modal/Modal';
import { SearchIcon, StrategyIcon } from '../../icons';
import { useStrategiesCatalog } from '../../context/StrategiesCatalogContext';
import { useStrategiesModal } from '../../context/StrategiesModalContext';
import { cx } from '../../lib/classNames';
import styles from './StrategiesCatalogModal.module.css';

/**
 * Browser modal for strategies — list fetched on first open from
 * /strategies/list. Detail modal lazily fetches /strategies/get/:id.
 */
export default function StrategiesCatalogModal() {
  const { catalogOpen, closeCatalog, openDetailForAdd } = useStrategiesModal();
  const { summaries, summariesLoading, summariesError, ensureSummaries } = useStrategiesCatalog();
  const [query, setQuery] = useState('');
  const [category, setCategory] = useState('all');

  useEffect(() => {
    if (catalogOpen) ensureSummaries().catch(() => {});
  }, [catalogOpen, ensureSummaries]);

  const items = useMemo(() => summaries ?? [], [summaries]);

  const categoryPills = useMemo(() => {
    const set = new Set();
    for (const s of items) if (s.category) set.add(s.category);
    return [{ id: 'all', label: 'All' }, ...Array.from(set).sort().map((c) => ({ id: c, label: c }))];
  }, [items]);

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase();
    return items.filter((s) => {
      if (category !== 'all' && s.category !== category) return false;
      if (!q) return true;
      return (
        s.name.toLowerCase().includes(q) ||
        s.acronym.toLowerCase().includes(q) ||
        (s.tags ?? []).some((t) => t.toLowerCase().includes(q))
      );
    });
  }, [items, query, category]);

  return (
    <Modal
      open={catalogOpen}
      onClose={closeCatalog}
      title="Strategies"
      icon={<StrategyIcon size={16} />}
      size="md"
    >
      <div className={styles.search}>
        <SearchIcon size={14} className={styles.searchIcon} />
        <input
          type="text"
          autoFocus
          placeholder="Search strategies by name, acronym or tag…"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          className={styles.input}
        />
        {query && (
          <button className={styles.clearBtn} onClick={() => setQuery('')}>Clear</button>
        )}
      </div>

      <ul className={styles.pills}>
        {categoryPills.map((c) => (
          <li key={c.id}>
            <button
              className={cx(styles.pill, category === c.id && styles.pillActive)}
              onClick={() => setCategory(c.id)}
            >
              {c.label}
            </button>
          </li>
        ))}
      </ul>

      <div className={styles.listWrap}>
        {summariesLoading && items.length === 0 && (
          <div className={styles.empty}>Loading strategies…</div>
        )}
        {summariesError && (
          <div className={styles.empty}>
            Couldn't load strategies.
          </div>
        )}
        {!summariesLoading && !summariesError && filtered.length === 0 && (
          <div className={styles.empty}>
            {items.length === 0
              ? 'No strategies available.'
              : 'No strategies match. Try a different search or category.'}
          </div>
        )}
        {filtered.length > 0 && (
          <ul className={styles.rows}>
            {filtered.map((s) => (
              <li key={s.id}>
                <button
                  className={styles.row}
                  onClick={() => openDetailForAdd(s.id)}
                >
                  <span className={styles.rowAcronym}>{s.acronym}</span>
                  <span className={styles.rowName}>{s.name}</span>
                  <span className={styles.stratTag}>STRAT</span>
                  <span className={styles.rowTags}>
                    {(s.tags ?? []).map((t) => (
                      <span key={t} className={styles.tag}>{t}</span>
                    ))}
                  </span>
                </button>
              </li>
            ))}
          </ul>
        )}
      </div>
    </Modal>
  );
}

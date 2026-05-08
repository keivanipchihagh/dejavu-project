import { useEffect, useMemo, useState } from 'react';
import Modal from '../../components/Modal/Modal';
import { SearchIcon, IndicatorIcon } from '../../icons';
import { useIndicatorsCatalog } from '../../context/IndicatorsCatalogContext';
import { useIndicatorsModal } from '../../context/IndicatorsModalContext';
import { paneFor } from '../../lib/indicatorDisplay';
import { cx } from '../../lib/classNames';
import styles from './IndicatorsCatalogModal.module.css';

/**
 * Browser modal — search + category pills + list of indicators fetched
 * from /indicators/list. Clicking a row calls openDetailForAdd(); the
 * detail modal stacks on top and lazily fetches /indicators/get/:id.
 */
export default function IndicatorsCatalogModal() {
  const { catalogOpen, closeCatalog, openDetailForAdd } = useIndicatorsModal();
  const { summaries, summariesLoading, summariesError, ensureSummaries } = useIndicatorsCatalog();
  const [query, setQuery] = useState('');
  const [category, setCategory] = useState('all');

  // Trigger the list fetch the first time the modal opens.
  useEffect(() => {
    if (catalogOpen) ensureSummaries().catch(() => { /* surfaced via summariesError */ });
  }, [catalogOpen, ensureSummaries]);

  const items = useMemo(() => summaries ?? [], [summaries]);

  // Categories are derived client-side from the loaded list.
  const categoryPills = useMemo(() => {
    const set = new Set();
    for (const i of items) if (i.category) set.add(i.category);
    return [{ id: 'all', label: 'All' }, ...Array.from(set).sort().map((c) => ({ id: c, label: c }))];
  }, [items]);

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase();
    return items.filter((ind) => {
      if (category !== 'all' && ind.category !== category) return false;
      if (!q) return true;
      return (
        ind.name.toLowerCase().includes(q) ||
        ind.acronym.toLowerCase().includes(q) ||
        (ind.tags ?? []).some((t) => t.toLowerCase().includes(q))
      );
    });
  }, [items, query, category]);

  return (
    <Modal
      open={catalogOpen}
      onClose={closeCatalog}
      title="Indicators"
      icon={<IndicatorIcon size={16} />}
      size="md"
    >
      <div className={styles.search}>
        <SearchIcon size={14} className={styles.searchIcon} />
        <input
          type="text"
          autoFocus
          placeholder="Search indicators by name, acronym or tag…"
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
          <div className={styles.empty}>Loading indicators…</div>
        )}
        {summariesError && (
          <div className={styles.empty}>
            Couldn't load indicators.
          </div>
        )}
        {!summariesLoading && !summariesError && filtered.length === 0 && (
          <div className={styles.empty}>
            {items.length === 0
              ? 'No indicators available.'
              : 'No indicators match. Try a different search or category.'}
          </div>
        )}
        {filtered.length > 0 && (
          <ul className={styles.rows}>
            {filtered.map((ind) => {
              const pane = paneFor(ind.id);
              return (
                <li key={ind.id}>
                  <button
                    className={styles.row}
                    onClick={() => openDetailForAdd(ind.id)}
                  >
                    <span className={styles.rowAcronym}>{ind.acronym}</span>
                    <span className={styles.rowName}>{ind.name}</span>
                    <span className={cx(styles.paneTag, styles[`pane_${pane}`])}>
                      {pane === 'price' ? 'overlay' : 'osc'}
                    </span>
                    <span className={styles.rowTags}>
                      {(ind.tags ?? []).map((t) => (
                        <span key={t} className={styles.tag}>{t}</span>
                      ))}
                    </span>
                  </button>
                </li>
              );
            })}
          </ul>
        )}
      </div>
    </Modal>
  );
}

import { CloseIcon } from '../../icons';
import { useIndicators } from '../../context/IndicatorsContext';
import { useStrategies } from '../../context/StrategiesContext';
import { useIndicatorsCatalog } from '../../context/IndicatorsCatalogContext';
import { useStrategiesCatalog } from '../../context/StrategiesCatalogContext';
import { cx } from '../../lib/classNames';
import styles from './ChartLegend.module.css';

/**
 * Top-left chart legend. Indicators and strategies are rendered as
 * visually distinct rows so the user can tell them apart at a glance:
 *
 *   - Indicators: outline chip, color swatch, acronym + numeric params
 *   - Strategies: filled chip with leading "STRAT" pill, win/loss count
 *
 * Definitions come from the catalog cache (details preferred, falling
 * back to summary, falling back to the id) so the chip renders even if
 * the detail fetch hasn't completed yet.
 */
export default function ChartLegend({
  onEditIndicator,
  onEditStrategy,
  strategyStats = {},
}) {
  const { applied: indicators, remove: removeIndicator } = useIndicators();
  const { applied: strategies, remove: removeStrategy } = useStrategies();
  const indCat = useIndicatorsCatalog();
  const stratCat = useStrategiesCatalog();

  if (indicators.length === 0 && strategies.length === 0) return null;

  return (
    <ul className={styles.list}>
      {strategies.map((inst) => {
        const def = stratCat.getDetails(inst.strategyId);
        const summary = stratCat.getSummary(inst.strategyId);
        const acronym = def?.acronym ?? summary?.acronym ?? inst.strategyId;
        const name = def?.name ?? summary?.name ?? inst.strategyId;
        const stats = strategyStats[inst.instanceId];
        return (
          <li
            key={inst.instanceId}
            className={cx(styles.chip, styles.chipStrategy)}
            style={{ '--strat-color': inst.color }}
          >
            <button
              className={styles.body}
              onClick={() => onEditStrategy(inst)}
              aria-label={`Edit ${name}`}
            >
              <span className={styles.stratTag}>STRAT</span>
              <span className={styles.acronym}>{acronym}</span>
              {stats && (
                <span className={styles.stats}>
                  <span className={cx(stats.wins >= stats.losses ? styles.win : styles.loss)}>
                    {stats.wins}W
                  </span>
                  <span className={styles.statSep}>·</span>
                  <span className={stats.losses > stats.wins ? styles.loss : styles.win}>
                    {stats.losses}L
                  </span>
                </span>
              )}
            </button>
            <button
              className={styles.removeBtn}
              onClick={(e) => { e.stopPropagation(); removeStrategy(inst.instanceId); }}
              aria-label={`Remove ${name}`}
            >
              <CloseIcon size={10} />
            </button>
          </li>
        );
      })}

      {indicators.map((inst) => {
        const def = indCat.getDetails(inst.indicatorId);
        const summary = indCat.getSummary(inst.indicatorId);
        const acronym = def?.acronym ?? summary?.acronym ?? inst.indicatorId;
        const name = def?.name ?? summary?.name ?? inst.indicatorId;
        const summaryText = def ? summarizeParams(def, inst.params) : null;
        return (
          <li key={inst.instanceId} className={cx(styles.chip, styles.chipIndicator)}>
            <button
              className={styles.body}
              onClick={() => onEditIndicator(inst)}
              aria-label={`Edit ${name}`}
            >
              <span className={styles.swatch} style={{ background: inst.color }} />
              <span className={styles.acronym}>{acronym}</span>
              {summaryText && <span className={styles.params}>{summaryText}</span>}
            </button>
            <button
              className={styles.removeBtn}
              onClick={(e) => { e.stopPropagation(); removeIndicator(inst.instanceId); }}
              aria-label={`Remove ${name}`}
            >
              <CloseIcon size={10} />
            </button>
          </li>
        );
      })}
    </ul>
  );
}

function summarizeParams(def, params) {
  const numeric = (def.parameters ?? []).filter(
    (p) => p.type === 'PARAMETER_INT' || p.type === 'PARAMETER_FLOAT',
  );
  if (!numeric.length) return null;
  return numeric.map((p) => params[p.name]).join(' · ');
}

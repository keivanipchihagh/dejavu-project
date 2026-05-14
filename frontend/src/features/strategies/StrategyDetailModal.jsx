import { useEffect, useState } from 'react';
import Modal from '../../components/Modal/Modal';
import { useStrategiesModal } from '../../context/StrategiesModalContext';
import { useStrategiesCatalog } from '../../context/StrategiesCatalogContext';
import { useStrategies } from '../../context/StrategiesContext';
import Markdown from '../../components/Markdown/Markdown';
import { StrategyIcon } from '../../icons';
import { defaultParams, defaultStrategyColor } from '../../lib/indicatorDisplay';
import { humanizeIdentifier } from '../../lib/format';
import { cx } from '../../lib/classNames';
import styles from './StrategyDetailModal.module.css';

/**
 * Stacks above the strategies catalog. Same two-mode (add/edit) shape as
 * the indicator detail modal — keeps the UX symmetric. Definition is
 * fetched lazily from /strategies/get/:id and cached.
 */
export default function StrategyDetailModal() {
  const { detail, closeDetail, closeCatalog } = useStrategiesModal();
  const { ensureDetails, getDetails, getSummary } = useStrategiesCatalog();
  const { apply, update, remove } = useStrategies();

  const strategyId = detail
    ? (detail.mode === 'add' ? detail.strategyId : detail.instance.strategyId)
    : null;

  const def = getDetails(strategyId);
  const summary = getSummary(strategyId);

  const [params, setParams] = useState({});
  const [color, setColor] = useState('#f5b14b');
  const [error, setError] = useState(null);

  useEffect(() => {
    if (!strategyId) return;
    setError(null);
    ensureDetails(strategyId).catch((err) => setError(err));
  }, [strategyId, ensureDetails]);

  useEffect(() => {
    if (!detail || !def) return;
    if (detail.mode === 'add') {
      setParams(defaultParams(def));
      setColor(defaultStrategyColor(def.id));
    } else {
      setParams({ ...detail.instance.params });
      setColor(detail.instance.color);
    }
  }, [detail, def]);

  if (!detail) {
    return <Modal open={false} onClose={closeDetail} title="" stacked />;
  }

  const isEdit = detail.mode === 'edit';
  const headerName = def?.acronym ?? summary?.acronym ?? strategyId;
  const displayName = def?.name ?? summary?.name ?? strategyId;
  const category = def?.category ?? summary?.category ?? '';

  const onConfirm = () => {
    if (!def) return;
    if (isEdit) {
      update(detail.instance.instanceId, { params, color });
    } else {
      apply(def.id, params);
    }
    closeDetail();
    closeCatalog();
  };

  const onRemove = () => {
    if (!isEdit) return;
    remove(detail.instance.instanceId);
    closeDetail();
  };

  return (
    <Modal
      open={!!detail}
      onClose={closeDetail}
      title={isEdit ? `Edit · ${headerName}` : `Add · ${headerName}`}
      icon={<StrategyIcon size={16} />}
      size="sm"
      stacked
      footer={(
        <>
          {isEdit && (
            <button className={cx(styles.btn, styles.btnDestructive)} onClick={onRemove}>
              Remove
            </button>
          )}
          <button className={styles.btn} onClick={closeDetail}>Cancel</button>
          <button
            className={cx(styles.btn, styles.btnPrimary)}
            onClick={onConfirm}
            disabled={!def}
          >
            {isEdit ? 'Reapply' : 'Add to chart'}
          </button>
        </>
      )}
    >
      <header className={styles.intro}>
        <h4 className={styles.name}>{displayName}</h4>
        <div className={styles.meta}>
          <span className={styles.stratTag}>STRAT</span>
          {def?.indicatorAcronym && def.indicatorAcronym !== '—' && (
            <span className={styles.indicatorTag}>uses {def.indicatorAcronym}</span>
          )}
          {category && <span className={styles.categoryTag}>{category}</span>}
        </div>
      </header>

      {error && (
        <p className={styles.errorBanner}>
          Couldn’t load strategy details. The artemis service may be unavailable.
        </p>
      )}

      {!def ? (
        <p className={styles.loading}>Loading…</p>
      ) : (
        <>
          {def.description ? (
            <div className={styles.desc}>
              <Markdown>{def.description}</Markdown>
            </div>
          ) : (
            <p className={styles.descEmpty}>No description provided.</p>
          )}

          <section className={styles.section}>
            <header className={styles.sectionHeader}>Parameters</header>
            {def.parameters.length === 0 ? (
              <p className={styles.noParams}>This strategy has no parameters.</p>
            ) : (
              <div className={styles.params}>
                {def.parameters.map((p) => (
                  <ParamField
                    key={p.name}
                    param={p}
                    value={params[p.name]}
                    onChange={(v) => setParams((s) => ({ ...s, [p.name]: v }))}
                  />
                ))}
              </div>
            )}
          </section>

          <section className={styles.section}>
            <header className={styles.sectionHeader}>Marker color</header>
            <ColorPicker value={color} onChange={setColor} />
          </section>
        </>
      )}
    </Modal>
  );
}

function ParamField({ param, value, onChange }) {
  if (param.type === 'PARAMETER_INT' || param.type === 'PARAMETER_FLOAT') {
    const isInt = param.type === 'PARAMETER_INT';
    return (
      <label className={styles.field}>
        <span className={styles.fieldLabel}>{humanizeIdentifier(param.name)}</span>
        <input
          type="number"
          className={styles.fieldInput}
          value={value ?? ''}
          min={param.numeric?.min}
          max={param.numeric?.max}
          step={param.numeric?.step ?? (isInt ? 1 : 0.1)}
          onChange={(e) => {
            const raw = e.target.value;
            if (raw === '') return onChange('');
            const n = Number(raw);
            if (Number.isNaN(n)) return;
            onChange(isInt ? Math.round(n) : n);
          }}
        />
      </label>
    );
  }
  if (param.type === 'PARAMETER_BOOL') {
    return (
      <label className={cx(styles.field, styles.fieldBool)}>
        <span className={styles.fieldLabel}>{humanizeIdentifier(param.name)}</span>
        <input
          type="checkbox"
          className={styles.fieldCheckbox}
          checked={!!value}
          onChange={(e) => onChange(e.target.checked)}
        />
      </label>
    );
  }
  if (param.type === 'PARAMETER_SELECT') {
    return (
      <label className={styles.field}>
        <span className={styles.fieldLabel}>{humanizeIdentifier(param.name)}</span>
        <select
          className={styles.fieldInput}
          value={value ?? param.options?.[0] ?? ''}
          onChange={(e) => onChange(e.target.value)}
        >
          {param.options?.map((opt) => (
            <option key={opt} value={opt}>{opt}</option>
          ))}
        </select>
      </label>
    );
  }
  return null;
}

const COLOR_SWATCHES = [
  '#f5b14b', '#ff9f6e', '#ff6e7a', '#f472b6',
  '#a78bfa', '#6aa9ff', '#5eead4', '#3ddc97',
  '#7df0dc', '#e6edf3',
];

function ColorPicker({ value, onChange }) {
  return (
    <div className={styles.swatches}>
      {COLOR_SWATCHES.map((c) => (
        <button
          key={c}
          type="button"
          className={cx(styles.swatch, value === c && styles.swatchActive)}
          style={{ background: c }}
          onClick={() => onChange(c)}
          aria-label={c}
        />
      ))}
    </div>
  );
}

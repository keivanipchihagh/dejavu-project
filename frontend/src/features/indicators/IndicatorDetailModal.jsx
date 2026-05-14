import { useEffect, useState } from 'react';
import Modal from '../../components/Modal/Modal';
import { useIndicatorsModal } from '../../context/IndicatorsModalContext';
import { useIndicatorsCatalog } from '../../context/IndicatorsCatalogContext';
import { useIndicators } from '../../context/IndicatorsContext';
import Markdown from '../../components/Markdown/Markdown';
import { IndicatorIcon } from '../../icons';
import { defaultIndicatorColor, defaultParams, paneFor } from '../../lib/indicatorDisplay';
import { humanizeIdentifier } from '../../lib/format';
import { cx } from '../../lib/classNames';
import styles from './IndicatorDetailModal.module.css';

/**
 * Stacks above the catalog modal. Two modes:
 *
 *   add  — user clicked an indicator in the catalog. CTA: "Add to chart".
 *   edit — user clicked a chip in the chart legend. CTA: "Reapply" + "Remove".
 *
 * Detail (description + parameters) is fetched from /indicators/get/:id
 * the first time we open it and cached for the rest of the session.
 */
export default function IndicatorDetailModal() {
  const { detail, closeDetail, closeCatalog } = useIndicatorsModal();
  const { ensureDetails, getDetails, getSummary } = useIndicatorsCatalog();
  const { apply, update, remove } = useIndicators();

  const indicatorId = detail
    ? (detail.mode === 'add' ? detail.indicatorId : detail.instance.indicatorId)
    : null;

  const def = getDetails(indicatorId);
  const summary = getSummary(indicatorId);

  const [params, setParams] = useState({});
  const [color, setColor] = useState('#5eead4');
  const [error, setError] = useState(null);

  // Fetch full details on demand.
  useEffect(() => {
    if (!indicatorId) return;
    setError(null);
    ensureDetails(indicatorId).catch((err) => setError(err));
  }, [indicatorId, ensureDetails]);

  // Sync the form state once def is loaded (or the user switches detail).
  useEffect(() => {
    if (!detail || !def) return;
    if (detail.mode === 'add') {
      setParams(defaultParams(def));
      setColor(defaultIndicatorColor(def.id));
    } else {
      setParams({ ...detail.instance.params });
      setColor(detail.instance.color);
    }
  }, [detail, def]);

  if (!detail) {
    return <Modal open={false} onClose={closeDetail} title="" stacked />;
  }

  const isEdit = detail.mode === 'edit';
  const headerName = def?.acronym ?? summary?.acronym ?? indicatorId;
  const displayName = def?.name ?? summary?.name ?? indicatorId;
  const category = def?.category ?? summary?.category ?? '';
  const pane = paneFor(indicatorId);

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
      icon={<IndicatorIcon size={16} />}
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
          <span className={cx(styles.paneTag, styles[`pane_${pane}`])}>
            {pane === 'price' ? 'overlay' : 'oscillator'}
          </span>
          {category && <span className={styles.categoryTag}>{category}</span>}
        </div>
      </header>

      {error && (
        <p className={styles.errorBanner}>
          Couldn’t load indicator details. The artemis service may be unavailable.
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
              <p className={styles.noParams}>This indicator has no parameters.</p>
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
            <header className={styles.sectionHeader}>Style</header>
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
  '#5eead4', '#7df0dc', '#3ddc97', '#a78bfa',
  '#6aa9ff', '#f472b6', '#ff9f6e', '#f5b14b',
  '#ff6e7a', '#e6edf3',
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

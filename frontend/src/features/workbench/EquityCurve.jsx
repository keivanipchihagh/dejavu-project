import { useMemo, useRef } from 'react';
import { makeLinearScale } from '../chart/scales';
import useResizeObserver from '../../hooks/useResizeObserver';
import styles from './EquityCurve.module.css';

/**
 * Compact equity-curve sparkline. Renders the running capital after
 * each trade as a single line, filled with a subtle gradient and
 * tinted by overall direction.
 */
export default function EquityCurve({ equity }) {
  const ref = useRef(null);
  const { width, height } = useResizeObserver(ref);

  const path = useMemo(() => {
    if (!equity?.length || width <= 0 || height <= 0) return null;
    const padX = 8;
    const padY = 8;
    let lo = Infinity, hi = -Infinity;
    for (const v of equity) { if (v < lo) lo = v; if (v > hi) hi = v; }
    if (lo === hi) { lo -= 1; hi += 1; }
    const xS = makeLinearScale(0, equity.length - 1, padX, width - padX);
    const yS = makeLinearScale(lo, hi, height - padY, padY);
    let d = '';
    for (let i = 0; i < equity.length; i += 1) {
      const x = xS(i);
      const y = yS(equity[i]);
      d += (i === 0 ? `M ${x} ${y}` : ` L ${x} ${y}`);
    }
    const lastX = xS(equity.length - 1);
    const fill = `${d} L ${lastX} ${height - padY} L ${padX} ${height - padY} Z`;
    return { line: d, fill };
  }, [equity, width, height]);

  const isUp = equity?.length ? equity[equity.length - 1] >= equity[0] : true;
  const stroke = isUp ? 'var(--c-up)' : 'var(--c-down)';

  return (
    <div className={styles.wrap} ref={ref}>
      {path && width > 0 && (
        <svg width={width} height={height} className={styles.svg}>
          <defs>
            <linearGradient id="eq-fill" x1="0" x2="0" y1="0" y2="1">
              <stop offset="0%" stopColor={stroke} stopOpacity={0.22} />
              <stop offset="100%" stopColor={stroke} stopOpacity={0} />
            </linearGradient>
          </defs>
          <path d={path.fill} fill="url(#eq-fill)" />
          <path
            d={path.line}
            fill="none"
            stroke={stroke}
            strokeWidth={1.4}
            strokeLinecap="round"
            strokeLinejoin="round"
          />
        </svg>
      )}
    </div>
  );
}

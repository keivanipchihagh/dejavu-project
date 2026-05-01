import { useEffect, useMemo, useRef, useState } from 'react';
import { useMarket } from '../../context/MarketContext';
import { useIndicators } from '../../context/IndicatorsContext';
import { useStrategies } from '../../context/StrategiesContext';
import useCandles from '../../hooks/useCandles';
import useResizeObserver from '../../hooks/useResizeObserver';
import { pickPrecision } from '../../lib/format';
import { mockStartingPrice } from '../../mocks/syntheticPrice';
import { computeIndicator } from './mockSeries';
import { computeStrategySignals } from './mockSignals';
import { useIndicatorsCatalog } from '../../context/IndicatorsCatalogContext';
import { ChevronRightIcon } from '../../icons';
import PricePane from './PricePane';
import OscillatorPane from './OscillatorPane';
import ChartLegend from './ChartLegend';
import useChartPan from './useChartPan';
import styles from './Chart.module.css';

const PRICE_MIN_HEIGHT = 200;
const OSC_PANE_HEIGHT = 120;

/**
 * Chart orchestrator. Reads candles + applied indicators, computes a
 * vertical layout for the price pane and one sub-pane per oscillator,
 * and renders everything into stacked SVGs.
 *
 * `onEditIndicator` is the bridge to the chart-level dashboard so
 * clicking a legend chip opens the same detail modal as the catalog.
 */
export default function Chart({ onEditIndicator, onEditStrategy }) {
  const { broker, market, timeframe } = useMarket();
  const { applied } = useIndicators();
  const { applied: appliedStrategies } = useStrategies();
  const indCat = useIndicatorsCatalog();
  const candles = useCandles(market, timeframe);

  const containerRef = useRef(null);
  const { width, height } = useResizeObserver(containerRef);

  const [hoveredIndex, setHoveredIndex] = useState(null);

  const pan = useChartPan(candles.length);

  // Brokers/markets/timeframes are fetched on mount; until they land,
  // bail out with a placeholder so we don't deref null.
  const ready = broker && market && timeframe;
  // Pick precision from the latest candle's close; fall back to a
  // synthetic starting price if no candles have arrived yet.
  const referencePrice = candles.length
    ? candles[candles.length - 1].close
    : (market ? mockStartingPrice(market.symbol) : 1);
  const precision = ready ? pickPrecision(referencePrice) : 2;

  // Slice the buffer into the visible window. visibleEnd is the exclusive
  // end index (right edge); visibleStart is the inclusive left edge.
  const visibleEnd = candles.length - pan.offset;
  const visibleStart = Math.max(0, visibleEnd - pan.visibleLen);
  const visibleCandles = useMemo(
    () => candles.slice(visibleStart, visibleEnd),
    [candles, visibleStart, visibleEnd],
  );

  // OHLC readout follows the cursor (relative to visible slice); falls
  // back to the rightmost visible candle (= live candle when at edge).
  const readoutCandle = (() => {
    if (!visibleCandles.length) return null;
    if (hoveredIndex != null && hoveredIndex >= 0 && hoveredIndex < visibleCandles.length) {
      return visibleCandles[hoveredIndex];
    }
    return visibleCandles[visibleCandles.length - 1];
  })();

  // Indicators compute over the visible slice — keeps lines anchored to
  // what the user actually sees as they pan.
  const { priceOverlays, oscillatorPanes } = useMemo(() => {
    const overlays = [];
    const oscs = [];
    for (const inst of applied) {
      const series = computeIndicator(visibleCandles, inst);
      if (!series) continue;
      if (series.pane === 'price') overlays.push({ instance: inst, series });
      else oscs.push({ instance: inst, series });
    }
    return { priceOverlays: overlays, oscillatorPanes: oscs };
  }, [applied, visibleCandles]);

  // Strategy overlays: signals + trades, on the visible slice.
  const strategyOverlays = useMemo(
    () => appliedStrategies.map((inst) => ({
      instance: inst,
      signals: computeStrategySignals(visibleCandles, inst),
    })),
    [appliedStrategies, visibleCandles],
  );

  // win/loss counts for legend chips
  const strategyStats = useMemo(() => {
    const out = {};
    for (const so of strategyOverlays) {
      const wins = so.signals.trades.filter((t) => t.pnl >= 0).length;
      const losses = so.signals.trades.length - wins;
      out[so.instance.instanceId] = { wins, losses };
    }
    return out;
  }, [strategyOverlays]);

  const oscPanesH = oscillatorPanes.length * OSC_PANE_HEIGHT;
  const priceH = Math.max(PRICE_MIN_HEIGHT, height - oscPanesH);

  // Pan handlers: wheel + drag. Both convert px → candle delta and call
  // pan.panBy. Wheel is throttled implicitly by event cadence.
  const dragRef = useRef(null);

  // Non-passive wheel listener so we can stop the page from scrolling.
  // Read pan + visibleCandles.length through refs so the listener
  // attaches once instead of on every candle tick.
  const wheelStateRef = useRef({ pan, hasCandles: visibleCandles.length > 0 });
  wheelStateRef.current = { pan, hasCandles: visibleCandles.length > 0 };
  useEffect(() => {
    const el = containerRef.current;
    if (!el) return undefined;
    const handler = (e) => {
      const { pan: p, hasCandles } = wheelStateRef.current;
      if (!hasCandles) return;
      e.preventDefault();
      // Horizontal trackpad gestures use deltaX; vertical wheels use deltaY.
      const delta = Math.abs(e.deltaX) > Math.abs(e.deltaY) ? e.deltaX : e.deltaY;
      p.panBy(-delta * p.wheelSensitivity);
    };
    el.addEventListener('wheel', handler, { passive: false });
    return () => el.removeEventListener('wheel', handler);
  }, []);

  const onMouseDownDrag = (e) => {
    if (e.button !== 0) return;
    const candleSlot = (width - PricePane.Y_AXIS_W) / Math.max(visibleCandles.length, 1);
    dragRef.current = {
      startX: e.clientX,
      startOffset: pan.offset,
      candleSlot: candleSlot || 1,
    };
    document.body.style.cursor = 'grabbing';
  };

  const onMouseMoveDrag = (e) => {
    const d = dragRef.current;
    if (!d) return;
    // Drag right (positive dx) reveals older candles ⇒ increase offset.
    const dxCandles = (e.clientX - d.startX) / d.candleSlot;
    pan.panTo(d.startOffset + dxCandles);
  };

  const endDrag = () => {
    if (!dragRef.current) return;
    dragRef.current = null;
    document.body.style.cursor = '';
  };

  return (
    <div className={styles.wrap}>
      <div className={styles.toolbar}>
        <div className={styles.toolbarLeft}>
          <span className={styles.live}>
            <span className={styles.liveDot} /> LIVE
          </span>
          <span className={styles.crumbs}>
            <span>{broker?.name ?? '—'}</span>
            <span className={styles.sep}>·</span>
            <span className="mono">{market?.pair ?? '—'}</span>
            <span className={styles.sep}>·</span>
            <span className="mono">{timeframe?.acronym?.toUpperCase() ?? '—'}</span>
          </span>
        </div>
        <div className={styles.toolbarRight}>
          {readoutCandle && (
            <OHLCReadout candle={readoutCandle} precision={precision} />
          )}
        </div>
      </div>

      <div
        className={styles.canvas}
        ref={containerRef}
        onMouseDown={onMouseDownDrag}
        onMouseMove={onMouseMoveDrag}
        onMouseUp={endDrag}
        onMouseLeave={endDrag}
      >
        {width > 0 && (
          <>
            <div className={styles.priceRegion} style={{ height: priceH }}>
              <PricePane
                width={width}
                height={priceH}
                candles={visibleCandles}
                priceOverlays={priceOverlays}
                strategyOverlays={strategyOverlays}
                precision={precision}
                hoveredIndex={hoveredIndex}
                onHoverChange={setHoveredIndex}
                showLastPriceMarker={pan.atLiveEdge}
                onStrategyClick={onEditStrategy}
              />
              <ChartLegend
                onEditIndicator={onEditIndicator}
                onEditStrategy={onEditStrategy}
                strategyStats={strategyStats}
              />
            </div>
            {oscillatorPanes.map(({ instance, series }) => (
              <div
                key={instance.instanceId}
                className={styles.oscRegion}
                style={{ height: OSC_PANE_HEIGHT }}
              >
                <button
                  className={styles.oscLegend}
                  onClick={() => onEditIndicator(instance)}
                >
                  <span className={styles.swatch} style={{ background: instance.color }} />
                  <span className={styles.oscAcronym}>
                    {indCat.getDetails(instance.indicatorId)?.acronym
                      ?? indCat.getSummary(instance.indicatorId)?.acronym
                      ?? instance.indicatorId}
                  </span>
                </button>
                <OscillatorPane
                  width={width}
                  height={OSC_PANE_HEIGHT}
                  candles={visibleCandles}
                  instance={instance}
                  series={series}
                />
              </div>
            ))}
            {!pan.atLiveEdge && (
              <button
                className={styles.latestBtn}
                onClick={pan.reset}
                aria-label="Jump to latest"
              >
                Latest
                <ChevronRightIcon size={12} />
              </button>
            )}
          </>
        )}
      </div>
    </div>
  );
}

function OHLCReadout({ candle, precision }) {
  const fmt = (n) => n.toLocaleString('en-US', {
    minimumFractionDigits: precision,
    maximumFractionDigits: precision,
  });
  const fmtVol = (n) => {
    if (n >= 1e9) return `${(n / 1e9).toFixed(2)}B`;
    if (n >= 1e6) return `${(n / 1e6).toFixed(2)}M`;
    if (n >= 1e3) return `${(n / 1e3).toFixed(2)}K`;
    return n.toFixed(0);
  };
  const isUp = candle.close >= candle.open;
  const cells = [
    ['O', fmt(candle.open)],
    ['H', fmt(candle.high)],
    ['L', fmt(candle.low)],
    ['C', fmt(candle.close)],
    ['V', fmtVol(candle.volume)],
  ];
  return (
    <div className={styles.ohlc}>
      {cells.map(([k, v]) => (
        <span key={k} className={styles.ohlcCell}>
          <span className={styles.ohlcKey}>{k}</span>
          <span
            className={styles.ohlcVal + (k === 'C' ? (isUp ? ` ${styles.up}` : ` ${styles.down}`) : '')}
          >
            {v}
          </span>
        </span>
      ))}
    </div>
  );
}

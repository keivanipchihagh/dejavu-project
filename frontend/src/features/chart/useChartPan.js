import { useEffect, useRef, useState } from 'react';

const VISIBLE_LEN = 140;          // candles shown at once
const WHEEL_SENSITIVITY = 0.04;   // candles per px of wheel delta

/**
 * Pan state for the chart.
 *
 *   - `offset`: number of candles we are panned back from the live edge.
 *               0 means we are looking at the latest candle on the right.
 *   - `visibleLen`: how many candles fit in the viewport.
 *
 * When new candles arrive (history grows), we *stay* at offset=0 to keep
 * tracking the live edge; if the user has panned back, we increment the
 * offset by the same delta so they keep looking at the same window.
 */
export default function useChartPan(historyLen) {
  const [offset, setOffset] = useState(0);
  const lastHistoryLen = useRef(historyLen);

  // Adjust offset when history grows so we don't lose our place.
  useEffect(() => {
    const prev = lastHistoryLen.current;
    if (historyLen > prev && offset > 0) {
      setOffset((o) => Math.min(o + (historyLen - prev), Math.max(historyLen - VISIBLE_LEN, 0)));
    }
    lastHistoryLen.current = historyLen;
  }, [historyLen]); // eslint-disable-line react-hooks/exhaustive-deps

  const maxOffset = Math.max(historyLen - VISIBLE_LEN, 0);

  const panBy = (deltaCandles) => {
    setOffset((o) => clampOffset(o + deltaCandles, maxOffset));
  };

  const panTo = (absoluteOffset) => {
    setOffset(clampOffset(absoluteOffset, maxOffset));
  };

  const reset = () => setOffset(0);

  return {
    offset,
    visibleLen: VISIBLE_LEN,
    maxOffset,
    panBy,
    panTo,
    reset,
    atLiveEdge: offset === 0,
    wheelSensitivity: WHEEL_SENSITIVITY,
  };
}

function clampOffset(value, maxOffset) {
  return Math.max(0, Math.min(maxOffset, value));
}

export { VISIBLE_LEN };

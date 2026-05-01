import { useEffect, useState } from 'react';
import { subscribeCandleStream } from '../mocks/candles';

const VIEWPORT_LEN = 260;

/**
 * Returns the most recent `VIEWPORT_LEN` candles for the given market/timeframe,
 * with the last candle ticking live. When a candle "closes" (timeframe boundary),
 * it's pushed to the array and a fresh in-progress candle takes its place.
 */
export default function useCandles(market, timeframe) {
  const [candles, setCandles] = useState([]);

  useEffect(() => {
    // Wait for the parent context to finish loading before subscribing.
    // The mock stream dereferences market.basePrice / timeframe.seconds.
    if (!market || !timeframe) return undefined;
    const sub = subscribeCandleStream(market, timeframe, (evt) => {
      if (evt.kind === 'tick') {
        setCandles((arr) => {
          if (arr.length === 0) return arr;
          const next = arr.slice();
          next[next.length - 1] = evt.candle;
          return next;
        });
      } else if (evt.kind === 'close') {
        setCandles((arr) => {
          const replaced = arr.slice();
          if (replaced.length) replaced[replaced.length - 1] = evt.candle;
          replaced.push(evt.next);
          // keep window sane
          return replaced.slice(-VIEWPORT_LEN);
        });
      }
    });

    setCandles(sub.history.slice(-VIEWPORT_LEN));
    return () => sub.unsubscribe();
  }, [market, timeframe]);

  return candles;
}

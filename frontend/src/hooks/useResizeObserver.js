import { useEffect, useRef, useState } from 'react';

/**
 * Tracks the content size of `ref.current`. Returns the latest
 * { width, height } in CSS pixels (rounded). Initial render: 0/0.
 */
export default function useResizeObserver(ref) {
  const [size, setSize] = useState({ width: 0, height: 0 });
  const rafRef = useRef(null);

  useEffect(() => {
    const el = ref.current;
    if (!el) return undefined;

    const ro = new ResizeObserver((entries) => {
      const entry = entries[0];
      if (!entry) return;
      const { width, height } = entry.contentRect;
      // coalesce to next frame to avoid layout thrash with many panes
      cancelAnimationFrame(rafRef.current);
      rafRef.current = requestAnimationFrame(() => {
        setSize({ width: Math.round(width), height: Math.round(height) });
      });
    });
    ro.observe(el);
    return () => {
      cancelAnimationFrame(rafRef.current);
      ro.disconnect();
    };
  }, [ref]);

  return size;
}

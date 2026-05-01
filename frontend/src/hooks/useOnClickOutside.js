import { useEffect } from 'react';

/**
 * Calls handler when a click happens outside any of the given refs.
 * Pass a single ref or an array of refs (for elements that share an outside).
 */
export default function useOnClickOutside(refs, handler, enabled = true) {
  useEffect(() => {
    if (!enabled) return undefined;
    const refList = Array.isArray(refs) ? refs : [refs];

    const onPointerDown = (e) => {
      for (const r of refList) {
        if (r?.current && r.current.contains(e.target)) return;
      }
      handler(e);
    };

    document.addEventListener('mousedown', onPointerDown);
    document.addEventListener('touchstart', onPointerDown);
    return () => {
      document.removeEventListener('mousedown', onPointerDown);
      document.removeEventListener('touchstart', onPointerDown);
    };
  }, [refs, handler, enabled]);
}

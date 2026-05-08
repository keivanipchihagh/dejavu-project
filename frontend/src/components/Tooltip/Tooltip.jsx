import { useCallback, useRef, useState } from 'react';
import { cx } from '../../lib/classNames';
import styles from './Tooltip.module.css';

const GAP = 8;

function getBubbleStyle(triggerRect, placement, wide) {
  const maxW = wide ? 280 : undefined;
  switch (placement) {
    case 'top':
      return {
        left: triggerRect.left + triggerRect.width / 2,
        top: triggerRect.top - GAP,
        transform: 'translate(-50%, -100%)',
        maxWidth: maxW,
      };
    case 'bottom':
      return {
        left: triggerRect.left + triggerRect.width / 2,
        top: triggerRect.bottom + GAP,
        transform: 'translate(-50%, 0)',
        maxWidth: maxW,
      };
    case 'left':
      return {
        left: triggerRect.left - GAP,
        top: triggerRect.top + triggerRect.height / 2,
        transform: 'translate(-100%, -50%)',
        maxWidth: maxW,
      };
    case 'right':
    default:
      return {
        left: triggerRect.right + GAP,
        top: triggerRect.top + triggerRect.height / 2,
        transform: 'translate(0, -50%)',
        maxWidth: maxW,
      };
  }
}

/**
 * JS-positioned tooltip rendered via position:fixed so it escapes any
 * overflow:hidden/auto ancestor (e.g. modal scroll containers).
 * Pass `wide` for multi-line explanatory tooltips (capped at 280px).
 */
export default function Tooltip({ label, placement = 'right', wide = false, children, className }) {
  const triggerRef = useRef(null);
  const [visible, setVisible] = useState(false);
  const [style, setStyle] = useState({});

  const show = useCallback(() => {
    if (!triggerRef.current) return;
    const rect = triggerRef.current.getBoundingClientRect();
    setStyle(getBubbleStyle(rect, placement, wide));
    setVisible(true);
  }, [placement, wide]);

  const hide = useCallback(() => setVisible(false), []);

  if (!label) return children;

  return (
    <span
      ref={triggerRef}
      className={cx(styles.wrap, className)}
      onMouseEnter={show}
      onMouseLeave={hide}
      onMouseDown={hide}
    >
      {children}
      {visible && (
        <span
          className={cx(styles.bubble, wide && styles.bubbleWide)}
          style={style}
          role="tooltip"
        >
          {label}
        </span>
      )}
    </span>
  );
}

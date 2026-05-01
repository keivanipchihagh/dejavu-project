import { useRef, useState } from 'react';
import { cx } from '../../lib/classNames';
import useOnClickOutside from '../../hooks/useOnClickOutside';
import useEscape from '../../hooks/useEscape';
import styles from './Dropdown.module.css';

/**
 * Generic anchored dropdown. The trigger receives `{ open, toggle, ref }`
 * via the `renderTrigger` prop so the caller controls the trigger's look.
 *
 *   <Dropdown
 *     align="right"
 *     renderTrigger={({ open, toggle, ref }) => <button ref={ref} onClick={toggle} />}
 *   >
 *     {(close) => <ul>...</ul>}
 *   </Dropdown>
 */
export default function Dropdown({
  renderTrigger,
  children,
  align = 'left',
  width,
  className,
  panelClassName,
}) {
  const [open, setOpen] = useState(false);
  const triggerRef = useRef(null);
  const panelRef = useRef(null);

  const close = () => setOpen(false);
  const toggle = () => setOpen((o) => !o);

  useOnClickOutside([triggerRef, panelRef], close, open);
  useEscape(close, open);

  return (
    <div className={cx(styles.root, className)}>
      {renderTrigger({ open, toggle, ref: triggerRef })}
      {open && (
        <div
          ref={panelRef}
          className={cx(styles.panel, styles[`align_${align}`], panelClassName)}
          style={width ? { width } : undefined}
          role="menu"
        >
          {typeof children === 'function' ? children(close) : children}
        </div>
      )}
    </div>
  );
}

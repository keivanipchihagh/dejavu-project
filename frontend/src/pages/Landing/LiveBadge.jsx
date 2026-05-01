import { useEffect, useState } from 'react';
import { health } from '../../lib/api';
import styles from './LiveBadge.module.css';

/**
 * Tiny "Live" / "Offline" pill that pings /health once on mount. Used in
 * the landing-page topbar to give visitors a real-time signal that the
 * backend is up.
 */
export default function LiveBadge() {
  const [status, setStatus] = useState('checking'); // 'checking' | 'live' | 'offline'

  useEffect(() => {
    const ctrl = new AbortController();
    health(ctrl.signal)
      .then(() => setStatus('live'))
      .catch((err) => {
        if (err?.name !== 'AbortError') setStatus('offline');
      });
    return () => ctrl.abort();
  }, []);

  const label = status === 'live' ? 'Live' : status === 'offline' ? 'Offline' : '...';
  return (
    <span className={`${styles.badge} ${styles[status]}`} title={`API status: ${label}`}>
      <span className={styles.dot} />
      {label}
    </span>
  );
}

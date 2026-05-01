import { useState } from 'react';
import { subscribeNewsletter } from '../../lib/api';
import { toastFromError, useToasts } from '../../context/ToastsContext';
import styles from './NewsletterForm.module.css';

/**
 * Inline email form for the landing page. POSTs to the public
 * /newsletters/create endpoint and surfaces the result via toast so the
 * landing page itself stays compact (single-screen requirement).
 */
export default function NewsletterForm() {
  const { pushToast } = useToasts();
  const [email, setEmail] = useState('');
  const [submitting, setSubmitting] = useState(false);
  const [done, setDone] = useState(false);

  const onSubmit = async (e) => {
    e.preventDefault();
    if (!email.trim() || submitting) return;
    setSubmitting(true);
    try {
      await subscribeNewsletter(email.trim());
      setDone(true);
      setEmail('');
      pushToast({ kind: 'success', title: 'Subscribed', message: 'Thanks — we\'ll be in touch.' });
    } catch (err) {
      pushToast(toastFromError(err, 'Subscription failed'));
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <form className={styles.form} onSubmit={onSubmit}>
      <input
        type="email"
        required
        placeholder="you@domain.com"
        className={styles.input}
        value={email}
        onChange={(e) => setEmail(e.target.value)}
        disabled={submitting || done}
      />
      <button type="submit" className={styles.btn} disabled={submitting || done}>
        {done ? 'Subscribed ✓' : submitting ? 'Sending…' : 'Notify me'}
      </button>
    </form>
  );
}

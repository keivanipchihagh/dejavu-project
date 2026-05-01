import { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import Modal from '../../components/Modal/Modal';
import { Logo } from '../../icons';
import { useAuth } from '../../context/AuthContext';
import { useToasts, toastFromError } from '../../context/ToastsContext';
import styles from './AuthModal.module.css';

/**
 * Combined login + register modal. A segmented tab at the top toggles
 * between modes — both modes share the same form fields below (name
 * fields fade in for register), so users never have to "switch modal".
 *
 *   mode = 'login' | 'register' | null
 *
 * On success: AuthContext sets the user → App.jsx swaps Landing for
 * AppLayout and the modal naturally unmounts. We close it explicitly
 * too so the underlying landing scroll position resets cleanly.
 */
export default function AuthModal({ mode, onClose, onSwitchMode }) {
  const open = mode === 'login' || mode === 'register';
  const isRegister = mode === 'register';

  const { login, register } = useAuth();
  const { pushToast } = useToasts();
  const navigate = useNavigate();

  const [firstName, setFirstName] = useState('');
  const [lastName, setLastName] = useState('');
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [pending, setPending] = useState(false);

  useEffect(() => {
    if (open) {
      setFirstName('');
      setLastName('');
      setEmail('');
      setPassword('');
      setPending(false);
    }
  }, [open]);

  const onSubmit = async (e) => {
    e.preventDefault();
    if (!email.trim() || !password) {
      pushToast({ kind: 'error', title: 'Email and password are required.' });
      return;
    }
    if (isRegister && (!firstName.trim() || !lastName.trim())) {
      pushToast({ kind: 'error', title: 'First and last name are required.' });
      return;
    }
    setPending(true);
    try {
      if (isRegister) {
        await register({ firstName: firstName.trim(), lastName: lastName.trim(), email: email.trim(), password });
      } else {
        await login(email.trim(), password);
      }
      navigate('/dashboard', { replace: true });
      onClose();
    } catch (err) {
      pushToast(toastFromError(err, isRegister ? 'Registration failed' : 'Login failed'));
      setPending(false);
    }
  };

  return (
    <Modal
      open={open}
      onClose={pending ? () => {} : onClose}
      title="Déjàvu"
      icon={<Logo size={18} />}
      size="sm"
    >
      <div className={styles.intro}>
        <p className={styles.lede}>
          {isRegister
            ? 'Create your account to start backtesting in seconds.'
            : 'Sign in to pick up where you left off.'}
        </p>
      </div>

      <div className={styles.tabs} role="tablist" aria-label="Authentication mode">
        <button
          role="tab"
          aria-selected={!isRegister}
          className={`${styles.tab} ${!isRegister ? styles.tabActive : ''}`}
          onClick={() => onSwitchMode('login')}
          disabled={pending}
          type="button"
        >
          Sign in
        </button>
        <button
          role="tab"
          aria-selected={isRegister}
          className={`${styles.tab} ${isRegister ? styles.tabActive : ''}`}
          onClick={() => onSwitchMode('register')}
          disabled={pending}
          type="button"
        >
          Create account
        </button>
      </div>

      <form className={styles.form} onSubmit={onSubmit} key={mode}>
        {isRegister && (
          <div className={styles.row}>
            <input
              type="text"
              className={styles.input}
              placeholder="First name"
              autoComplete="given-name"
              value={firstName}
              onChange={(e) => setFirstName(e.target.value)}
              autoFocus
              disabled={pending}
            />
            <input
              type="text"
              className={styles.input}
              placeholder="Last name"
              autoComplete="family-name"
              value={lastName}
              onChange={(e) => setLastName(e.target.value)}
              disabled={pending}
            />
          </div>
        )}
        <input
          type="email"
          className={styles.input}
          placeholder="you@domain.com"
          autoComplete="email"
          value={email}
          onChange={(e) => setEmail(e.target.value)}
          autoFocus={!isRegister}
          disabled={pending}
        />
        <input
          type="password"
          className={styles.input}
          placeholder="Password"
          autoComplete={isRegister ? 'new-password' : 'current-password'}
          value={password}
          onChange={(e) => setPassword(e.target.value)}
          disabled={pending}
        />
        {isRegister && (
          <p className={styles.hint}>
            8+ chars, with an uppercase letter, a lowercase letter, a number,
            and one of <code>!@#$%^&amp;*</code>.
          </p>
        )}

        <button
          type="submit"
          className={styles.submit}
          disabled={pending}
        >
          {pending
            ? (isRegister ? 'Creating account…' : 'Signing in…')
            : (isRegister ? 'Create account' : 'Sign in')}
        </button>
      </form>
    </Modal>
  );
}

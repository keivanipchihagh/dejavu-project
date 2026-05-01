import { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import Modal from '../../components/Modal/Modal';
import { UserIcon } from '../../icons';
import { useAuth } from '../../context/AuthContext';
import { useToasts, toastFromError } from '../../context/ToastsContext';
import styles from './AuthModal.module.css';

/**
 * Combined login + register modal. Mode comes in as a prop so the
 * landing page's CTAs can open the modal in either state and a switch
 * link at the bottom flips between them without remounting.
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

  // Reset the form whenever the modal re-opens.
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
      // Always land on /dashboard after a successful login/register so
      // the user starts inside the app proper, regardless of which URL
      // the landing page was originally served at.
      navigate('/dashboard', { replace: true });
      onClose();
    } catch (err) {
      // Surface the backend's message verbatim — it knows whether
      // the issue is bad creds, weak password, duplicate email, etc.
      pushToast(toastFromError(err, isRegister ? 'Registration failed' : 'Login failed'));
      setPending(false);
    }
  };

  return (
    <Modal
      open={open}
      onClose={pending ? () => {} : onClose}
      title={isRegister ? 'Create account' : 'Welcome back'}
      icon={<UserIcon size={16} />}
      size="sm"
    >
      <form className={styles.form} onSubmit={onSubmit}>
        {isRegister && (
          <div className={styles.row}>
            <Field
              label="First name"
              autoComplete="given-name"
              value={firstName}
              onChange={setFirstName}
              autoFocus
              disabled={pending}
            />
            <Field
              label="Last name"
              autoComplete="family-name"
              value={lastName}
              onChange={setLastName}
              disabled={pending}
            />
          </div>
        )}
        <Field
          label="Email"
          type="email"
          autoComplete="email"
          value={email}
          onChange={setEmail}
          autoFocus={!isRegister}
          disabled={pending}
        />
        <Field
          label="Password"
          type="password"
          autoComplete={isRegister ? 'new-password' : 'current-password'}
          value={password}
          onChange={setPassword}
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
          className={`${styles.btn} ${styles.btnPrimary}`}
          disabled={pending}
        >
          {pending
            ? (isRegister ? 'Creating account…' : 'Signing in…')
            : (isRegister ? 'Create account' : 'Sign in')}
        </button>

        <p className={styles.switchRow}>
          {isRegister ? (
            <>
              Already have an account?{' '}
              <button
                type="button"
                className={styles.switchLink}
                onClick={() => onSwitchMode('login')}
                disabled={pending}
              >
                Sign in
              </button>
            </>
          ) : (
            <>
              New here?{' '}
              <button
                type="button"
                className={styles.switchLink}
                onClick={() => onSwitchMode('register')}
                disabled={pending}
              >
                Create an account
              </button>
            </>
          )}
        </p>
      </form>
    </Modal>
  );
}

function Field({ label, type = 'text', value, onChange, autoFocus, disabled, autoComplete }) {
  return (
    <label className={styles.field}>
      <span className={styles.fieldLabel}>{label}</span>
      <input
        type={type}
        className={styles.input}
        value={value}
        onChange={(e) => onChange(e.target.value)}
        autoFocus={autoFocus}
        disabled={disabled}
        autoComplete={autoComplete}
      />
    </label>
  );
}

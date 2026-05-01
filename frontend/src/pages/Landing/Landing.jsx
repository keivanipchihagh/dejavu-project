import { useState } from 'react';
import { Logo } from '../../icons';
import AuthModal from './AuthModal';
import styles from './Landing.module.css';

/**
 * Pre-auth landing page. Two CTAs (Login / Register) open the same
 * AuthModal in different modes. Designed to be naturally scrollable —
 * the page should feel like a real product page, not a constrained
 * iframe.
 */
export default function Landing() {
  const [authMode, setAuthMode] = useState(null); // 'login' | 'register' | null

  return (
    <div className={styles.page}>
      <header className={styles.topbar}>
        <div className={styles.brand}>
          <Logo size={28} />
          <span className={styles.brandName}>dejavu</span>
        </div>
        <nav className={styles.nav}>
          <button className={styles.navBtn} onClick={() => setAuthMode('login')}>
            Login
          </button>
          <button
            className={`${styles.navBtn} ${styles.navBtnPrimary}`}
            onClick={() => setAuthMode('register')}
          >
            Get started
          </button>
        </nav>
      </header>

      <section className={styles.hero}>
        <h1 className={styles.heroTitle}>
          Backtest. Optimize. Trade.
        </h1>
        <p className={styles.heroLede}>
          A workbench for systematic traders — chart your markets,
          author strategies, and run them against real candles in seconds.
        </p>
        <div className={styles.heroCta}>
          <button
            className={`${styles.cta} ${styles.ctaPrimary}`}
            onClick={() => setAuthMode('register')}
          >
            Create free account
          </button>
          <button className={styles.cta} onClick={() => setAuthMode('login')}>
            I already have an account
          </button>
        </div>
      </section>

      <section className={styles.features}>
        <Feature
          title="Build strategies you can trust"
          body="Wire your indicators into a strategy, then watch it run on a year of real candles. Every signal, every position, every PnL is on the chart."
        />
        <Feature
          title="Replay any backtest"
          body="Click a past run and the chart freezes on its candles with the BUY/SELL markers overlaid. Resume live with a single button."
        />
        <Feature
          title="Real-time alerts"
          body="Subscribe a strategy to a market and get notified the moment it fires — with a tone that tells you the side at a glance."
        />
      </section>

      <footer className={styles.footer}>
        <span>© Dejavu</span>
        <span className={styles.footerSep}>·</span>
        <span>Built for traders, by a trader</span>
      </footer>

      <AuthModal
        mode={authMode}
        onClose={() => setAuthMode(null)}
        onSwitchMode={setAuthMode}
      />
    </div>
  );
}

function Feature({ title, body }) {
  return (
    <article className={styles.feature}>
      <h3 className={styles.featureTitle}>{title}</h3>
      <p className={styles.featureBody}>{body}</p>
    </article>
  );
}

import { useState } from 'react';
import { Logo } from '../../icons';
import AuthModal from './AuthModal';
import LiveBadge from './LiveBadge';
import NewsletterForm from './NewsletterForm';
import ParticleNetwork from './ParticleNetwork';
import styles from './Landing.module.css';

/**
 * Pre-auth landing page. Single-screen (no scroll) — particle-network
 * canvas sits behind a hero, a 3-card feature row, and a newsletter
 * signup. Two CTAs (Login / Register) open the same AuthModal in
 * different modes.
 */
export default function Landing() {
  const [authMode, setAuthMode] = useState(null); // 'login' | 'register' | null

  return (
    <div className={styles.page}>
      <ParticleNetwork />

      <header className={styles.topbar}>
        <div className={styles.brand}>
          <Logo size={28} />
          <div className={styles.brandText}>
            <span className={styles.wordmark}>Déjàvu</span>
            <span className={styles.tagline}>autonomous trading console</span>
          </div>
          <LiveBadge />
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

      <main className={styles.main}>
        <div className={styles.center}>
          <section className={styles.hero}>
            <h1 className={styles.heroTitle}>Backtest. Optimize. Trade. Automate.</h1>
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

          <section className={styles.newsletter}>
            <div className={styles.newsletterText}>
              <h2 className={styles.newsletterTitle}>Get early access</h2>
              <p className={styles.newsletterLede}>
                We&apos;re shipping fast. Drop your email and we&apos;ll let you know when new things land.
              </p>
            </div>
            <NewsletterForm />
          </section>
        </div>

        <section className={styles.features}>
          <Feature
            title="Real-time alerts"
            body="Subscribe a strategy to a market and get notified the moment it fires."
          />
          <Feature
            title="Strategies you can trust"
            body="Wire indicators into a strategy, run it on real candles, see every signal on the chart."
          />
          <Feature
            title="Replay any backtest"
            body="Click a past run — chart freezes on its candles with BUY/SELL markers. Resume live with one button."
          />
        </section>
      </main>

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

import { useState } from "react";
import { Link } from "react-router-dom";
import { Logo } from "../components/Logo.jsx";
import { API_BASE } from "../api/client.js";

const stats = [
  { value: "99.9%", label: "Tick Accuracy" },
  { value: "10ms", label: "Alert Latency" },
  { value: "500+", label: "Indicators" },
  { value: "1000+", label: "Strategies" },
];

function AuthModal({ mode, onClose, onSwitch }) {
  const isLogin = mode === "login";
  const [firstName, setFirstName] = useState("");
  const [lastName, setLastName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [status, setStatus] = useState(null);
  const [message, setMessage] = useState("");

  const handleSubmit = async () => {
    setStatus("loading");
    setMessage("");
    try {
      if (isLogin) {
        const res = await fetch(`${API_BASE}/auth/login`, {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ email, password }),
        });
        if (!res.ok) {
          const body = await res.json().catch(() => null);
          throw new Error(body?.message || `API ${res.status}`);
        }
        const data = await res.json();
        localStorage.setItem("token", data.accessToken);
        localStorage.setItem("user", JSON.stringify(data.user));
        window.location.href = "/studio";
      } else {
        const res = await fetch(`${API_BASE}/auth/register`, {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ firstName, lastName, email, password }),
        });
        if (!res.ok) {
          const body = await res.json().catch(() => null);
          throw new Error(body?.message || `API ${res.status}`);
        }
        setStatus("success");
        setMessage("Account created! Please login.");
        setTimeout(() => onSwitch(), 1500);
      }
    } catch (err) {
      setStatus("error");
      setMessage(err.message);
    }
  };

  const handleSwitch = () => {
    setStatus(null);
    setMessage("");
    setEmail("");
    setPassword("");
    setFirstName("");
    setLastName("");
    onSwitch();
  };

  return (
    <div className="modal-overlay" onClick={onClose}>
      <form className="modal modal-md" onClick={(e) => e.stopPropagation()} onSubmit={(e) => { e.preventDefault(); handleSubmit(); }}>
        <div className="modal-header">
          <h3>{isLogin ? "Login" : "Create Account"}</h3>
          <button type="button" className="modal-close" onClick={onClose}>
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round"><line x1="18" y1="6" x2="6" y2="18" /><line x1="6" y1="6" x2="18" y2="18" /></svg>
          </button>
        </div>
        <div className="modal-body">
          {!isLogin && (
            <div className="field-row">
              <div className="field">
                <label className="field-label">First Name</label>
                <input type="text" placeholder="John" value={firstName} onChange={(e) => setFirstName(e.target.value)} />
              </div>
              <div className="field">
                <label className="field-label">Last Name</label>
                <input type="text" placeholder="Doe" value={lastName} onChange={(e) => setLastName(e.target.value)} />
              </div>
            </div>
          )}
          <div className="field">
            <label className="field-label">Email</label>
            <input type="email" placeholder="you@example.com" value={email} onChange={(e) => setEmail(e.target.value)} />
          </div>
          <div className="field">
            <label className="field-label">Password</label>
            <input type="password" placeholder="••••••••" value={password} onChange={(e) => setPassword(e.target.value)} />
          </div>
          {message && (
            <p className={`landing-waitlist-msg ${status === "success" ? "success" : "error"}`}>{message}</p>
          )}
        </div>
        <div className="modal-footer" style={{ flexDirection: "column", alignItems: "stretch", gap: "12px" }}>
          <button
            type="submit"
            className="btn btn-primary"
            style={{ width: "100%", justifyContent: "center", padding: "10px" }}
            disabled={status === "loading"}
          >
            {status === "loading" ? "Please wait..." : isLogin ? "Login" : "Create Account"}
          </button>
          <p className="auth-switch">
            {isLogin ? "Don't have an account?" : "Already have an account?"}{" "}
            <button type="button" onClick={handleSwitch}>{isLogin ? "Register" : "Login"}</button>
          </p>
        </div>
      </form>
    </div>
  );
}

export default function LandingPage() {
  const [authMode, setAuthMode] = useState(null);
  const [waitlistEmail, setWaitlistEmail] = useState("");
  const [waitlistStatus, setWaitlistStatus] = useState(null); // "loading" | "success" | "error"
  const [waitlistMsg, setWaitlistMsg] = useState("");
  const [newsletterEmail, setNewsletterEmail] = useState("");
  const [newsletterStatus, setNewsletterStatus] = useState(null);
  const [newsletterMsg, setNewsletterMsg] = useState("");

  const handleNewsletterSubmit = async (e) => {
    e.preventDefault();
    if (!newsletterEmail) return;
    setNewsletterStatus("loading");
    try {
      const res = await fetch(`${API_BASE}/newsletters/create`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ email: newsletterEmail }),
      });
      if (!res.ok) {
        const body = await res.json().catch(() => null);
        throw new Error(body?.message || `API ${res.status}`);
      }
      setNewsletterStatus("success");
      setNewsletterMsg("You're subscribed! Stay tuned.");
      setNewsletterEmail("");
    } catch (err) {
      setNewsletterStatus("error");
      setNewsletterMsg(err.message);
    }
  };

  const handleWaitlistSubmit = async (e) => {
    e.preventDefault();
    if (!waitlistEmail) return;
    setWaitlistStatus("loading");
    try {
      const res = await fetch(`${API_BASE}/wishlists/create`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ email: waitlistEmail }),
      });
      if (!res.ok) {
        const body = await res.json().catch(() => null);
        throw new Error(body?.message || `API ${res.status}`);
      }
      setWaitlistStatus("success");
      setWaitlistMsg("You're on the list! We'll be in touch.");
      setWaitlistEmail("");
    } catch (err) {
      setWaitlistStatus("error");
      setWaitlistMsg(err.message);
    }
  };

  return (
    <div className="landing">
      {/* Navbar */}
      <nav className="landing-nav">
        <div className="landing-nav-inner">
          <Link to="/" className="landing-logo">
            <Logo size={28} />
            <span>Dejavu Project</span>
          </Link>
          <div className="landing-nav-links">
            <Link to="/studio">Studio</Link>
            <Link to="/studio">Monitor</Link>
            <Link to="/studio">Wishlist</Link>
          </div>
          <div className="landing-nav-actions">
            <button className="landing-btn-login" onClick={() => setAuthMode("login")}>
              <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d="M20 21v-2a4 4 0 00-4-4H8a4 4 0 00-4 4v2" /><circle cx="12" cy="7" r="4" /></svg>
              Login
            </button>
            <button className="landing-btn-start" onClick={() => setAuthMode("register")}>Get Started</button>
          </div>
        </div>
      </nav>

      {/* Hero */}
      <section className="landing-hero">
        <div className="landing-hero-bg" />
        <div className="landing-hero-content">
          <h1 className="landing-hero-title">
            OPTIMIZE TRADING <br />STRATEGIES ON THE FLY
          </h1>
          <p className="landing-hero-desc">
            The ultimate platform for exploring strategies, combining approaches, finding optimal
            configurations, and validating with walk-forward analysis. Run simulations and monitor
            real-time performance with institutional-grade precision.
          </p>
          <div className="landing-stats">
            {stats.map((s) => (
              <div key={s.label} className="landing-stat">
                <span className="landing-stat-value">{s.value}</span>
                <span className="landing-stat-label">{s.label}</span>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* Waitlist */}
      <section className="landing-waitlist">
        <div className="landing-waitlist-inner">
          <h2 className="landing-waitlist-title">Join the Waitlist</h2>
          <p className="landing-waitlist-desc">
            Be the first to know when we launch. Get early access to institutional-grade
            strategy optimization tools.
          </p>
          <form className="landing-waitlist-form" onSubmit={handleWaitlistSubmit}>
            <input
              type="email"
              className="landing-waitlist-input"
              placeholder="you@example.com"
              value={waitlistEmail}
              onChange={(e) => setWaitlistEmail(e.target.value)}
              required
            />
            <button
              type="submit"
              className="landing-btn-start"
              disabled={waitlistStatus === "loading"}
            >
              {waitlistStatus === "loading" ? "Joining..." : "Join Waitlist"}
            </button>
          </form>
          {waitlistMsg && (
            <p className={`landing-waitlist-msg ${waitlistStatus === "success" ? "success" : "error"}`}>
              {waitlistMsg}
            </p>
          )}
        </div>
      </section>

      {/* Footer */}
      <footer className="landing-footer">
        <div className="landing-footer-inner">
          <div className="landing-footer-brand">
            <div className="landing-footer-logo">
              <Logo size={22} />
              <span>Dejavu Project</span>
            </div>
            <p className="landing-footer-tagline">
              The ultimate platform for exploring, combining, and optimizing trading strategy
              configurations with walk-forward validation and institutional-grade simulation precision.
            </p>
            <form className="landing-footer-newsletter" onSubmit={handleNewsletterSubmit}>
              <input
                type="email"
                className="landing-footer-newsletter-input"
                placeholder="you@example.com"
                value={newsletterEmail}
                onChange={(e) => setNewsletterEmail(e.target.value)}
                required
              />
              <button
                type="submit"
                className="landing-footer-newsletter-btn"
                disabled={newsletterStatus === "loading"}
              >
                {newsletterStatus === "loading" ? "..." : "\u2192"}
              </button>
            </form>
            {newsletterMsg && (
              <p className={`landing-waitlist-msg ${newsletterStatus === "success" ? "success" : "error"}`}>
                {newsletterMsg}
              </p>
            )}
            <div className="landing-footer-socials">
              <a href="#" aria-label="Twitter"><svg width="18" height="18" viewBox="0 0 24 24" fill="currentColor"><path d="M18.244 2.25h3.308l-7.227 8.26 8.502 11.24H16.17l-5.214-6.817L4.99 21.75H1.68l7.73-8.835L1.254 2.25H8.08l4.713 6.231zm-1.161 17.52h1.833L7.084 4.126H5.117z"/></svg></a>
              <a href="#" aria-label="Discord"><svg width="18" height="18" viewBox="0 0 24 24" fill="currentColor"><path d="M20.317 4.37a19.791 19.791 0 00-4.885-1.515.074.074 0 00-.079.037c-.21.375-.444.864-.608 1.25a18.27 18.27 0 00-5.487 0 12.64 12.64 0 00-.617-1.25.077.077 0 00-.079-.037A19.736 19.736 0 003.677 4.37a.07.07 0 00-.032.027C.533 9.046-.32 13.58.099 18.057a.082.082 0 00.031.057 19.9 19.9 0 005.993 3.03.078.078 0 00.084-.028c.462-.63.874-1.295 1.226-1.994a.076.076 0 00-.041-.106 13.107 13.107 0 01-1.872-.892.077.077 0 01-.008-.128 10.2 10.2 0 00.372-.292.074.074 0 01.077-.01c3.928 1.793 8.18 1.793 12.062 0a.074.074 0 01.078.01c.12.098.246.198.373.292a.077.077 0 01-.006.127 12.299 12.299 0 01-1.873.892.077.077 0 00-.041.107c.36.698.772 1.362 1.225 1.993a.076.076 0 00.084.028 19.839 19.839 0 006.002-3.03.077.077 0 00.032-.054c.5-5.177-.838-9.674-3.549-13.66a.061.061 0 00-.031-.03z"/></svg></a>
              <a href="#" aria-label="GitHub"><svg width="18" height="18" viewBox="0 0 24 24" fill="currentColor"><path d="M12 2C6.477 2 2 6.484 2 12.017c0 4.425 2.865 8.18 6.839 9.504.5.092.682-.217.682-.483 0-.237-.008-.868-.013-1.703-2.782.605-3.369-1.343-3.369-1.343-.454-1.158-1.11-1.466-1.11-1.466-.908-.62.069-.608.069-.608 1.003.07 1.531 1.032 1.531 1.032.892 1.53 2.341 1.088 2.91.832.092-.647.35-1.088.636-1.338-2.22-.253-4.555-1.113-4.555-4.951 0-1.093.39-1.988 1.029-2.688-.103-.253-.446-1.272.098-2.65 0 0 .84-.27 2.75 1.026A9.564 9.564 0 0112 6.844c.85.004 1.705.115 2.504.337 1.909-1.296 2.747-1.027 2.747-1.027.546 1.379.202 2.398.1 2.651.64.7 1.028 1.595 1.028 2.688 0 3.848-2.339 4.695-4.566 4.943.359.309.678.92.678 1.855 0 1.338-.012 2.419-.012 2.747 0 .268.18.58.688.482A10.019 10.019 0 0022 12.017C22 6.484 17.522 2 12 2z"/></svg></a>
            </div>
          </div>
          <div className="landing-footer-columns">
            <div className="landing-footer-col">
              <h4>Platform</h4>
              <a href="#">Backtesting Engine</a>
              <a href="#">Strategy Optimizer</a>
              <a href="#">Walk-Forward Analysis</a>
              <a href="#">Real-time Monitor</a>
              <a href="#">Strategy Library</a>
              <a href="#">API Access</a>
            </div>
            <div className="landing-footer-col">
              <h4>Resources</h4>
              <a href="#">Documentation</a>
              <a href="#">Trading Academy</a>
              <a href="#">Market Insights</a>
              <a href="#">Strategy Library</a>
              <a href="#">Changelog</a>
            </div>
            <div className="landing-footer-col">
              <h4>Company</h4>
              <a href="#">About Us</a>
              <a href="#">Careers</a>
              <a href="#">Security</a>
              <a href="#">Contact</a>
              <a href="#">Partners</a>
            </div>
          </div>
        </div>
        <div className="landing-footer-bottom">
          <p className="landing-footer-copy">&copy; 2026 Dejavu Project. All rights reserved.</p>
          <div className="landing-footer-bottom-right">
            <div className="landing-footer-links">
              <a href="#">Privacy Policy</a>
              <a href="#">Terms of Service</a>
              <a href="#">Risk Disclosure</a>
            </div>
            <div className="landing-footer-status">
              <span className="landing-status-dot" />
              Systems Operational
            </div>
          </div>
        </div>
      </footer>

      {/* Auth Modal */}
      {authMode && (
        <AuthModal
          mode={authMode}
          onClose={() => setAuthMode(null)}
          onSwitch={() => setAuthMode(authMode === "login" ? "register" : "login")}
        />
      )}
    </div>
  );
}

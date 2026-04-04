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

  return (
    <div className="modal-overlay" onClick={onClose}>
      <div className="modal modal-md" onClick={(e) => e.stopPropagation()}>
        <div className="modal-header">
          <h3>{isLogin ? "Login" : "Create Account"}</h3>
          <button className="modal-close" onClick={onClose}>
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round"><line x1="18" y1="6" x2="6" y2="18" /><line x1="6" y1="6" x2="18" y2="18" /></svg>
          </button>
        </div>
        <div className="modal-body">
          {!isLogin && (
            <div className="field-row">
              <div className="field">
                <label className="field-label">First Name</label>
                <input type="text" placeholder="John" />
              </div>
              <div className="field">
                <label className="field-label">Last Name</label>
                <input type="text" placeholder="Doe" />
              </div>
            </div>
          )}
          <div className="field">
            <label className="field-label">Email</label>
            <input type="email" placeholder="you@example.com" />
          </div>
          <div className="field">
            <label className="field-label">Password</label>
            <input type="password" placeholder="••••••••" />
          </div>
        </div>
        <div className="modal-footer" style={{ flexDirection: "column", alignItems: "stretch", gap: "12px" }}>
          <button className="btn btn-primary" style={{ width: "100%", justifyContent: "center", padding: "10px" }}>
            {isLogin ? "Login" : "Create Account"}
          </button>
          <p className="auth-switch">
            {isLogin ? "Don't have an account?" : "Already have an account?"}{" "}
            <button onClick={onSwitch}>{isLogin ? "Register" : "Login"}</button>
          </p>
        </div>
      </div>
    </div>
  );
}

export default function LandingPage() {
  const [authMode, setAuthMode] = useState(null);
  const [waitlistEmail, setWaitlistEmail] = useState("");
  const [waitlistStatus, setWaitlistStatus] = useState(null); // "loading" | "success" | "error"
  const [waitlistMsg, setWaitlistMsg] = useState("");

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
          <div className="landing-footer-left">
            <p className="landing-footer-copy">&copy; 2026 Dejavu Project. All rights reserved.</p>
            <div className="landing-footer-links">
              <a href="#">Privacy Policy</a>
              <a href="#">Terms of Service</a>
            </div>
          </div>
          <div className="landing-footer-status">
            <span className="landing-status-dot" />
            Systems Operational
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

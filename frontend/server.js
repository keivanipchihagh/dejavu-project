import express from "express";
import { createProxyMiddleware } from "http-proxy-middleware";
import path from "path";
import { fileURLToPath } from "url";

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const dist = path.join(__dirname, "dist");
const port = Number(process.env.PORT ?? 80);
const apiTarget = process.env.API_UPSTREAM ?? "http://artemis:80";

const app = express();

// Baseline security headers for every response — SPA HTML, static
// assets, and proxied API alike. CSP is tight enough to block inline
// scripts (Vite emits a single hashed bundle) but allows inline styles
// because some chart/3rd-party CSS injects style attributes at runtime.
// HSTS belongs at the reverse proxy where TLS terminates, not here.
app.use((_req, res, next) => {
  res.setHeader("X-Content-Type-Options", "nosniff");
  res.setHeader("X-Frame-Options", "DENY");
  res.setHeader("Referrer-Policy", "no-referrer");
  res.setHeader("Permissions-Policy", "geolocation=(), microphone=(), camera=()");
  res.setHeader(
    "Content-Security-Policy",
    [
      "default-src 'self'",
      "script-src 'self'",
      "style-src 'self' 'unsafe-inline'",
      "img-src 'self' data:",
      "font-src 'self' data:",
      "connect-src 'self'",
      "frame-ancestors 'none'",
      "base-uri 'self'",
      "form-action 'self'",
    ].join("; "),
  );
  next();
});

// Do NOT mount at "/api" with app.use("/api", ...): Express strips the mount path from req.url,
// so the proxy would forward /v1/indicators/list instead of /api/v1/indicators/list and Artemis returns 404.
//
// Proxy timeouts must comfortably exceed the artemis server-side
// request timeout (30s) so the proxy doesn't 503 a request that the
// backend is still processing. 60s gives a 2x cushion — if artemis
// can't finish in 60s it'll cancel itself and respond, and we'll
// surface whatever it returns instead of a confusing "API unavailable".
app.use(
  createProxyMiddleware({
    pathFilter: "/api",
    target: apiTarget,
    changeOrigin: true,
    timeout: 60_000,
    proxyTimeout: 60_000,
    on: {
      error(err, _req, res) {
        if (res.writableEnded) return;
        // Log the underlying cause so a real upstream-down (rather
        // than a slow handler) is debuggable from frontend logs.
        console.error("[proxy] upstream error:", err?.code || err?.message || err);
        res.status(502).type("text/plain").send("upstream error");
      },
    },
  })
);

app.use(express.static(dist));
app.use((_req, res) => {
  res.sendFile(path.join(dist, "index.html"));
});

app.listen(port, "0.0.0.0", () => {
  console.log(`listening on ${port}, api → ${apiTarget}`);
});

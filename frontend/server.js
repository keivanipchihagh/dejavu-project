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
app.use(
  createProxyMiddleware({
    pathFilter: "/api",
    target: apiTarget,
    changeOrigin: true,
    timeout: 10_000,
    proxyTimeout: 10_000,
    on: {
      error(_err, _req, res) {
        if (res.writableEnded) return;
        res.status(503).type("text/plain").send("API unavailable");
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

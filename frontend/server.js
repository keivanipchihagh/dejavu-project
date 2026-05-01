import express from "express";
import { createProxyMiddleware } from "http-proxy-middleware";
import path from "path";
import { fileURLToPath } from "url";

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const dist = path.join(__dirname, "dist");
const port = Number(process.env.PORT ?? 80);
const apiTarget = process.env.API_UPSTREAM ?? "http://artemis:80";

const app = express();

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
  // eslint-disable-next-line no-console -- startup log for containers
  console.log(`listening on ${port}, api → ${apiTarget}`);
});

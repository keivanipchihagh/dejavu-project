import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// Artemis HTTP (grpc-gateway). Use 127.0.0.1 to avoid Node IPv6 localhost quirks.
const artemisHttp = process.env.ARTEMIS_HTTP_URL ?? "http://127.0.0.1:80";

export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    proxy: {
      "/api": {
        target: artemisHttp,
        changeOrigin: true,
      },
    },
  },
  // `vite preview` does not use `server.proxy` unless mirrored here — without it,
  // GET /api/v1/* hits the preview static server and returns 404.
  preview: {
    proxy: {
      "/api": {
        target: artemisHttp,
        changeOrigin: true,
      },
    },
  },
});

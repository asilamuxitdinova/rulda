import { defineConfig } from "vite";
import vue from "@vitejs/plugin-vue";

// In development, Vite serves the app on :5173 and forwards API calls to the
// Go backend started with `make run` in ../backend (port 8090).
const backend = process.env.RULDA_BACKEND_URL ?? "http://127.0.0.1:8090";

export default defineConfig({
  plugins: [vue()],
  server: {
    host: "127.0.0.1",
    port: 5173,
    strictPort: true,
    proxy: {
      "/api": backend,
      "/healthz": backend,
    },
  },
});

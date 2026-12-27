/// <reference types="vitest/config" />
import { rmSync } from "node:fs";
import { fileURLToPath, URL } from "node:url";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";
import { defineConfig, type Plugin } from "vite";

// public/mockServiceWorker.js is only for npm run dev:mock; a release does not ship it.
const dropMockWorker = (): Plugin => ({
  name: "drop-mock-worker",
  apply: "build",
  closeBundle() {
    rmSync(fileURLToPath(new URL("./dist/mockServiceWorker.js", import.meta.url)), { force: true });
  },
});

// npm run dev: /api goes to the Go server (API_TARGET, default http://localhost:8080).
// npm run dev:mock: /api is answered in the browser from src/mocks (.env.mock).
export default defineConfig({
  plugins: [react(), tailwindcss(), dropMockWorker()],
  resolve: { alias: { "@": fileURLToPath(new URL("./src", import.meta.url)) } },
  server: {
    port: 3000,
    // The OIDC routes are the server's too: the sign-in screen sends the browser back to them.
    proxy: Object.fromEntries(
      ["/api", "/oauth2", "/.well-known"].map((path) => [
        path,
        { target: process.env.API_TARGET ?? "http://localhost:8080", changeOrigin: true },
      ])
    ),
  },
  test: {
    environment: "jsdom",
    globals: true,
    setupFiles: ["./src/test/setup.ts"],
    include: ["src/**/*.test.{ts,tsx}"],
    css: false,
  },
});

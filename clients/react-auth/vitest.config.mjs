import { defineConfig } from "vitest/config";

export default defineConfig({
  test: {
    environment: "jsdom",
    include: ["test/**/*.test.{ts,tsx}"],
    env: {
      HOST_RESOURCE_APP: "app.example.com",
      HOST_AUTH_APP: "auth.example.com",
    },
  },
  esbuild: { jsx: "automatic" },
});

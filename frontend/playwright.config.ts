import { defineConfig, devices } from "@playwright/test";

// mock: the screens on the fake /api (npm run dev:mock), no server needed.
// stack: the built app served by the Go server with its database (E2E_BASE_URL, see e2e/compose.yaml).
const mockPort = 3100;

export default defineConfig({
  testDir: "./e2e",
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 1 : 0,
  reporter: process.env.CI ? [["list"], ["html", { open: "never" }]] : "list",
  use: { trace: "retain-on-failure", screenshot: "only-on-failure" },
  projects: [
    {
      name: "mock",
      testDir: "./e2e/mock",
      use: { ...devices["Desktop Chrome"], baseURL: `http://localhost:${mockPort}` },
    },
    {
      name: "stack",
      testDir: "./e2e/stack",
      use: { ...devices["Desktop Chrome"], baseURL: process.env.E2E_BASE_URL ?? "http://localhost:8000" },
    },
  ],
  webServer: process.argv.some((a) => a.includes("stack"))
    ? undefined
    : { command: `npm run dev:mock -- --port ${mockPort} --strictPort`, port: mockPort, reuseExistingServer: !process.env.CI },
});

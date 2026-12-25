import { defineConfig, devices } from "@playwright/test";

const port = 4173;

export default defineConfig({
  testDir: "./tests/e2e",
  fullyParallel: true,
  forbidOnly: Boolean(process.env.CI),
  retries: process.env.CI ? 2 : 0,
  // A CI runner does nothing else during the browser tests, so every core drives a browser.
  workers: process.env.CI ? "100%" : undefined,
  reporter: process.env.CI ? [["github"], ["html", { open: "never" }]] : "list",
  use: { baseURL: `http://localhost:${port}`, trace: "on-first-retry" },
  projects: [
    { name: "chromium", use: { ...devices["Desktop Chrome"] } },
    { name: "mobile", use: { ...devices["Pixel 7"] } },
  ],
  // The demo build (VITE_API_MOCK=true): the shell shows only what the API vouches for, and no API runs here.
  webServer: {
    command: `pnpm vite build --outDir dist/e2e && pnpm vite preview --outDir dist/e2e --port ${port} --strictPort`,
    env: { VITE_API_MOCK: "true" },
    port,
    reuseExistingServer: !process.env.CI,
  },
});

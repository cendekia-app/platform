import { defineConfig, devices } from "@playwright/test";

const api = process.env.LIVE_API;
if (!api || !/^http:\/\/127\.0\.0\.1:\d+$/.test(api)) {
  throw new Error("Run TestSavingsBrowser to start an isolated local API");
}

const baseURL = "http://127.0.0.1:4183";

export default defineConfig({
  testDir: "./tests/live",
  testMatch: process.env.LIVE_TEACHER ? "roles.spec.ts" : "savings.spec.ts",
  workers: 1,
  projects: [
    {
      name: "real-backend",
      use: { ...devices["Desktop Chrome"], baseURL, serviceWorkers: "block" },
    },
  ],
  webServer: {
    command:
      "pnpm vite build --outDir dist/live && pnpm vite preview --outDir dist/live --host 127.0.0.1 --port 4183 --strictPort",
    env: { VITE_API_MOCK: "false", VITE_API_URL: api, VITE_APP_ENV: "local" },
    url: baseURL,
    timeout: 180_000,
  },
});

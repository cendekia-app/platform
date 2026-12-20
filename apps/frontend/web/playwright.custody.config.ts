import { defineConfig, devices } from "@playwright/test";

// Layout and failure-path fixtures only. The real API suite lives in tests/live.
const baseURL = "http://127.0.0.1:4184";
export default defineConfig({
  testDir: "./tests/custody",
  workers: 1,
  use: {
    ...devices["Desktop Chrome"],
    baseURL,
    viewport: { width: 360, height: 640 },
    serviceWorkers: "block",
  },
  webServer: {
    command:
      "pnpm vite build --outDir dist/custody && pnpm vite preview --outDir dist/custody --host 127.0.0.1 --port 4184 --strictPort",
    env: { VITE_API_MOCK: "false", VITE_API_URL: baseURL, VITE_APP_ENV: "local" },
    url: baseURL,
    timeout: 180000,
  },
});

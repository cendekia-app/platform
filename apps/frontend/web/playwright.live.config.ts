import { defineConfig, devices } from "@playwright/test";

/** TestLiveStack sets this: it already serves the web build, one origin per role. */
const stack = process.env.LIVE_ROLES;

const api = process.env.LIVE_API;
if (!stack && (!api || !/^http:\/\/127\.0\.0\.1:\d+$/.test(api))) {
  throw new Error("Run TestSavingsBrowser or TestLiveStack to start an isolated local API");
}

const baseURL = "http://127.0.0.1:4183";

export default defineConfig({
  testDir: "./tests/live",
  // LIVE_GREP=presensi runs the journeys whose title or file matches.
  grep: process.env.LIVE_GREP ? new RegExp(process.env.LIVE_GREP) : undefined,
  // Playwright empties this folder when it starts, so two runs at once need one each.
  outputDir: process.env.LIVE_OUT ?? "test-results",
  testMatch: stack
    ? "*.stack.spec.ts"
    : process.env.LIVE_TEACHER
      ? "roles.spec.ts"
      : "savings.spec.ts",
  workers: 1,
  projects: [
    {
      name: "real-backend",
      use: { ...devices["Desktop Chrome"], baseURL, serviceWorkers: "block" },
    },
  ],
  webServer: stack
    ? undefined
    : {
        command:
          "pnpm vite build --outDir dist/live && pnpm vite preview --outDir dist/live --host 127.0.0.1 --port 4183 --strictPort",
        env: { VITE_API_MOCK: "false", VITE_API_URL: api ?? "", VITE_APP_ENV: "local" },
        url: baseURL,
        timeout: 180_000,
      },
});

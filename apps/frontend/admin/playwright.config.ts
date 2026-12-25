import { defineConfig, devices } from "@playwright/test";

const port = 4174;
const signInPort = 4175;

export default defineConfig({
  testDir: "./tests/e2e",
  fullyParallel: true,
  forbidOnly: Boolean(process.env.CI),
  retries: process.env.CI ? 2 : 0,
  workers: process.env.CI ? "100%" : undefined,
  reporter: process.env.CI ? [["github"], ["html", { open: "never" }]] : "list",
  use: { baseURL: `http://localhost:${port}`, trace: "on-first-retry" },
  projects: [
    { name: "chromium", use: { ...devices["Desktop Chrome"] } },
    { name: "mobile", use: { ...devices["Pixel 7"] } },
  ],
  webServer: [
    {
      command: `pnpm vite build --outDir dist/e2e && pnpm vite preview --outDir dist/e2e --port ${port} --strictPort`,
      port,
      reuseExistingServer: !process.env.CI,
    },
    {
      // The same console with a Clerk key; its Clerk is tests/e2e/fake-clerk.tsx.
      command: `pnpm vite build --config tests/e2e/sign-in.vite.ts --outDir dist/sign-in && pnpm vite preview --config tests/e2e/sign-in.vite.ts --outDir dist/sign-in --port ${signInPort} --strictPort`,
      port: signInPort,
      env: { VITE_CLERK_PUBLISHABLE_KEY: "pk_test_synthetic" },
      reuseExistingServer: !process.env.CI,
    },
  ],
});

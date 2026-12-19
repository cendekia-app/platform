import { fileURLToPath, URL } from "node:url";

import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

export default defineConfig({
  plugins: [react()],
  resolve: { alias: { "~": fileURLToPath(new URL("./src", import.meta.url)) } },
  test: {
    environment: "jsdom",
    globals: true,
    setupFiles: ["./vitest.setup.ts"],
    // Above the 5 s async query timeout in vitest.setup.ts, so a slow query fails on its own message.
    testTimeout: 15_000,
    include: [
      "src/**/*.test.{ts,tsx}",
      "mocks/**/*.test.ts",
      "tests/integration/**/*.test.{ts,tsx}",
    ],
    coverage: { provider: "v8", reporter: ["text", "lcov"], include: ["src/**"] },
  },
});

import { fileURLToPath, URL } from "node:url";

import { messagesInOneModule } from "@cendekia/i18n/vitest-plugin";
import react from "@vitejs/plugin-react";
import { configDefaults, defineConfig } from "vitest/config";

const icons = [
  "@heroicons/react/16/solid",
  "@heroicons/react/20/solid",
  "@heroicons/react/24/outline",
  "@heroicons/react/24/solid",
  "@phosphor-icons/react",
];

export default defineConfig({
  plugins: [react(), messagesInOneModule()],
  resolve: { alias: { "~": fileURLToPath(new URL("./src", import.meta.url)) } },
  test: {
    // Set on story pull requests: run only the tests that import what changed since this commit.
    // Generated code is not in git, so its sources rerun everything.
    changed: process.env.VITEST_CHANGED_FROM || false,
    forceRerunTriggers: [
      ...configDefaults.forceRerunTriggers,
      "**/packages/i18n/{src/locales/**,project.inlang/settings.json,vitest-plugin.ts}",
      "**/openapi.yaml",
      "**/pnpm-lock.yaml",
      "**/mocks/**",
      // Read from disk by portal-offline.test.ts.
      "**/packages/ui/src/styles/globals.css",
    ],
    globals: true,
    // Above the 5 s async query timeout in vitest.setup.ts, so a slow query fails on its own message.
    testTimeout: 15_000,
    coverage: { provider: "v8", reporter: ["text", "lcov"], include: ["src/**"] },
    // jsdom and the API mocks cost more than most tests that load them, so only tests that need a page get them.
    projects: [
      {
        // Logic: *.test.ts runs in Node.
        test: {
          name: "logic",
          environment: "node",
          include: ["{src,mocks,tests/integration}/**/*.test.ts"],
          exclude: ["**/*.dom.test.ts"],
        },
      },
      {
        // Screens, and logic that reads the page, storage or the API: *.test.tsx and *.dom.test.ts.
        test: {
          name: "page",
          environment: "jsdom",
          setupFiles: ["./vitest.setup.ts"],
          // The icon packages are thousands of small files; bundled, each loads as one.
          deps: { optimizer: { client: { enabled: true, include: icons } } },
          include: ["{src,mocks,tests/integration}/**/*.{test.tsx,dom.test.ts}"],
        },
      },
    ],
  },
});

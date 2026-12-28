import { defineConfig } from "vitest/config";

export default defineConfig({
  test: {
    environment: "jsdom",
    globals: true,
    setupFiles: ["./vitest.setup.ts"],
    // The icon packages are thousands of small files; bundled, each loads as one.
    deps: {
      optimizer: {
        client: {
          enabled: true,
          include: [
            "@heroicons/react/20/solid",
            "@heroicons/react/24/outline",
            "@phosphor-icons/react",
          ],
        },
      },
    },
  },
});

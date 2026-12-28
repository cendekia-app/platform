import { defineConfig } from "vite";

/** Bundles the program that writes the sites. The sites themselves need no bundler: they hold no script. */
export default defineConfig({
  build: { ssr: "src/build.ts", target: "node24" },
  ssr: { noExternal: [/^@cendekia\//] },
});

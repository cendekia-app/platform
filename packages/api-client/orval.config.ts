import { existsSync, readdirSync, readFileSync } from "node:fs";

import { defineConfig } from "orval";

/**
 * One TanStack Query client per backend module whose openapi.yaml has operations, found under
 * modules/; output goes to src/gen/<module>/ (not committed, built by
 * the `gen` target). The zod schemas are in @cendekia/contracts. A new module needs no change here.
 */
const modules = "../../apps/backend/modules";
const specs = readdirSync(modules)
  .map((m) => ({ m, input: `${modules}/${m}/openapi.yaml` }))
  .filter(({ input }) => existsSync(input) && /^paths:/m.test(readFileSync(input, "utf-8")));

export default defineConfig(
  Object.fromEntries(
    specs.map(({ m, input }) => [
      m,
      {
        input,
        output: {
          mode: "single",
          target: `src/gen/${m}/${m}.ts`,
          client: "react-query",
          baseUrl: `/api/v1/${m}`,
          httpClient: "fetch",
          mock: { generators: [{ type: "msw", useExamples: true }] },
          override: {
            mutator: { path: "src/fetcher.ts", name: "apiFetch" },
            query: { version: 5 },
          },
        },
      },
    ]),
  ),
);

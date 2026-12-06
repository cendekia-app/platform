import { existsSync, readdirSync, readFileSync } from "node:fs";

import { defineConfig } from "orval";

/**
 * One zod module per backend module whose openapi.yaml has operations, found under
 * modules/; output goes to src/gen/<module>.ts (not committed, built by the `gen`
 * target). Framework-free, so any frontend or server code can validate with the
 * same rules as the API. A new module needs no change here.
 */
const modules = "../../apps/backend/modules";
const specs = readdirSync(modules)
  .map((m) => ({ m, input: `${modules}/${m}/openapi.yaml` }))
  .filter(({ input }) => existsSync(input) && /^paths:/m.test(readFileSync(input, "utf-8")));

export default defineConfig(
  Object.fromEntries(
    specs.map(({ m, input }) => [
      m,
      { input, output: { mode: "single", target: `src/gen/${m}.ts`, client: "zod" } },
    ]),
  ),
);

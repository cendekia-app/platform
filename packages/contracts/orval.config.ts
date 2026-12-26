import { existsSync, readdirSync, readFileSync } from "node:fs";

import { defineConfig, type OpenApiSchemaObject, type OverrideOutput } from "orval";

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

// Orval handles individual properties but omits object size bounds.
// Count only keys that survive JSON serialization, including explicit nulls.
type Schema = Exclude<OpenApiSchemaObject, boolean>;
const contractValidation = {
  zod: {
    strict: { body: true, response: true },
    schemaExtension: [
      {
        type: "object" as const,
        format: "",
        validatorsGenerator({ minProperties, maxProperties }: Schema) {
          if (minProperties === undefined && maxProperties === undefined) return null;
          const min = minProperties ?? 0;
          const max = maxProperties ?? Number.MAX_SAFE_INTEGER;
          return {
            callable: (value: object) => {
              const count = Object.values(value).filter((item) => item !== undefined).length;
              return count >= min && count <= max;
            },
            bindings: { min, max },
          };
        },
      },
    ],
  },
};

// Webhooks whose signed body is raw bytes (format binary): zod has no length check for a
// Blob, and only the provider sends these, so no client needs a body schema for them.
const rawBodies = {
  receiveEmailProviderEvents: { zod: { generate: { body: false } } },
};

// Per-module overrides. A module adds its own key here; a module without one gets orval's
// defaults. people's request bodies pick one selector (an id or a match token), and its
// oneOf must reject a body that carries both, so it renders as zod.xor.
const overrides: Partial<Record<string, OverrideOutput>> = {
  org: contractValidation,
  document: contractValidation,
  billing: contractValidation,
  entitlement: contractValidation,
  importer: contractValidation,
  notify: { operations: rawBodies },
  people: { zod: { ...contractValidation.zod, generateXor: true } },
  privacy: contractValidation,
  roster: contractValidation,
  setting: contractValidation,
};

export default defineConfig(
  Object.fromEntries(
    specs.map(({ m, input }) => [
      m,
      {
        input,
        output: {
          mode: "single",
          target: `src/gen/${m}.ts`,
          client: "zod",
          override: overrides[m] ?? {},
        },
      },
    ]),
  ),
);

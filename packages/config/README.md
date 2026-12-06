# @cendekia/config

Shared TypeScript configuration. Every project extends one of these presets:

| Preset                | Used by                                                                   |
| --------------------- | ------------------------------------------------------------------------- |
| `tsconfig/base.json`  | Base for every other preset; `packages/core` and `packages/observability` |
| `tsconfig/react.json` | `apps/frontend/web`, `packages/ui`, `packages/api-client`                 |
| `tsconfig/node.json`  | Scripts, repo tools, and config files (`*.config.ts`)                     |

The oxlint (`.oxlintrc.json`), oxfmt (`.oxfmtrc.json`), commitlint, lefthook, and knip configs live at the repo root because those tools look for them there.

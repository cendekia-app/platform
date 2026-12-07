---
id: generated-code
name: Generated code in sync
mode: error
---

Generated files: `**/*_gen.go` (sqlc), every module's `openapi.yaml`, `packages/api-client/src/gen/**`,
`packages/contracts/src/gen/**`, `**/route-tree.gen.ts`, `packages/i18n/src/paraglide/**`.

Fail if either is true:

- A generated file changed but none of its sources changed in this pull request (a hand edit). Sources: `.sql`
  query files and migrations for sqlc; Huma operations in Go (`adapters/http`) for openapi.yaml; openapi.yaml for the
  api-client and contracts packages; route files under `apps/frontend/*/src/routes` for the route tree; message
  files for Paraglide.
- A source changed in a way that changes generated output (a new or changed operation, query, route or message)
  but the matching generated files did not change.

Name the file. The fix is to run `pnpm gen` and commit the result (`@coderabbitai run regenerate`).
Pass otherwise.

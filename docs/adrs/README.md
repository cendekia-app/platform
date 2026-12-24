# Architecture Decision Records

How decisions are recorded: [0001](0001-record-architecture-decisions.md). Run `pnpm new:adr "Decision title"` to create a record from the [template](template.md).

| No.                                                                                | Decision                                                              | Status   |
| ---------------------------------------------------------------------------------- | --------------------------------------------------------------------- | -------- |
| [0001](0001-record-architecture-decisions.md)                                      | Record architecture decisions as ADRs                                 | Proposed |
| [0002](0002-english-repo-indonesian-product.md)                                    | English in the repository, Indonesian in the product                  | Proposed |
| [0003](0003-nx-pnpm-monorepo.md)                                                   | Nx and pnpm monorepo with only the backend and the web app            | Proposed |
| [0004](0004-go-modular-monolith.md)                                                | Go modular monolith: fx modules with clean architecture inside        | Proposed |
| [0005](0005-openapi-from-go-code.md)                                               | OpenAPI generated from Go code with Huma, linted with vacuum          | Proposed |
| [0006](0006-postgres-multi-tenancy.md)                                             | PostgreSQL multi-tenancy: the unit is the tenant, with RLS            | Proposed |
| [0007](0007-append-only-ledger.md)                                                 | Append-only double-entry ledger in integer rupiah                     | Proposed |
| [0008](0008-clerk-identity-only.md)                                                | Clerk for identity only, authorization in the access module           | Proposed |
| [0009](0009-hosting.md)                                                            | Hosting on Cloud Run, Neon and Cloudflare in Singapore                | Proposed |
| [0010](0010-deploy-units.md)                                                       | One binary: an api service, scheduled jobs and a migrate command      | Proposed |
| [0011](0011-environments.md)                                                       | Separate local, development, staging and production environments      | Proposed |
| [0012](0012-observability.md)                                                      | Observability with OpenTelemetry and Grafana Cloud only               | Proposed |
| [0013](0013-feature-flags-in-postgres.md)                                          | Feature flags in PostgreSQL                                           | Proposed |
| [0014](0014-testing-strategy.md)                                                   | Testing with the standard library, property tests and real PostgreSQL | Proposed |
| [0015](0015-code-quality-tooling.md)                                               | oxlint, oxfmt, knip, lefthook and commitlint                          | Proposed |
| [0016](0016-ci-and-dependencies.md)                                                | One billing-aware CI job, and monthly grouped Dependabot updates      | Proposed |
| [0017](0017-web-app-structure.md)                                                  | Web app with Vite, React and TanStack Router                          | Proposed |
| [0018](0018-name-packages-for-what-they-hold-and-add-them-on-a-second-consumer.md) | Name packages for what they hold and add them on a second consumer    | Proposed |
| [0019](0019-one-backend-module-per-sellable-unit.md)                               | One backend module per sellable unit                                  | Proposed |
| [0020](0020-seed-demo-data-from-one-scenario.md)                                   | Seed demo data from one scenario                                      | Proposed |
| [0021](0021-give-family-requests-their-own-scope-and-database-role.md)             | Give family requests their own scope and database role                | Proposed |

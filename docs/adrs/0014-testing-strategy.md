# 0014. Testing with the standard library, property tests and real PostgreSQL

- Status: Proposed
- Date: 2026-12-04
- Deciders: Fariz

## Context

The bugs that matter here are in money, tenant isolation and the wiring between the binary and the database. A
mocked database would not catch them.

## Decision

- Go uses the standard `testing` package everywhere; no assertion framework (testify, Ginkgo).
- Unit tests sit next to the code. Invariants get property tests with `pgregory.net/rapid`; parsers get native fuzz
  tests.
- `apps/backend/tests/integration` (build tag `integration`) runs packages against a real PostgreSQL from
  Testcontainers: one container per package, a fresh database per test (`tests/testpg`).
- `apps/backend/tests/e2e` (build tag `e2e`) builds the real binary, runs `migrate` as the owner and `serve` as a
  role under row-level security, and drives it over HTTP.
- Web: Vitest beside the code, Playwright in `apps/frontend/web/tests/e2e`, MSW for API mocks.
- CI runs every Go test with `-race`.

## Consequences

- Integration and e2e tests need Docker locally and in CI.
- Property tests found two real bugs on their first run: a ledger sum that wrapped to zero, and the formatting of
  the smallest rupiah value.

---
id: tests
name: Tests
paths:
  - "**/*_test.go"
  - "**/*.test.ts"
  - "**/*.test.tsx"
  - "**/*.spec.ts"
  - "apps/backend/tests/**"
  - "apps/frontend/**/e2e/**"
---

- A test is never skipped, weakened or deleted to get green: flag `t.Skip`, `it.skip`, `test.only`, removed
  assertions, widened tolerances, and expected values changed to match new output without a reason in the PR.
- A bug fix starts with a test that fails without the fix.
- Levels: use cases get table tests with in-memory fakes; balances and ledgers get `rapid` property tests; anything
  with SQL, RLS or transactions gets an integration test on real Postgres (`tests/testpg`); web logic gets Vitest;
  user journeys get Playwright.
- Tests are deterministic: a fake `value.Clock`, no sleeps, no network, no order dependence.
- Synthetic data only.

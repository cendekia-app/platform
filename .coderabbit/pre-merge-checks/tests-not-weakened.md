---
id: tests-not-weakened
name: Tests not weakened
mode: error
paths:
  - "**/*_test.go"
  - "**/*.test.ts"
  - "**/*.test.tsx"
  - "**/*.spec.ts"
  - "apps/backend/tests/**"
  - "vitest.config.*"
  - "**/playwright.config.*"
  - ".golangci.yml"
  - ".github/workflows/**"
---

Fail if the pull request, without a stated reason in its description that a reviewer would accept:

- adds t.Skip, it.skip, describe.skip, test.skip, .only, or a build tag that stops a test from running;
- deletes a test or an assertion, or loosens one (a wider tolerance, a weaker matcher, an expected value changed to
  match new output);
- lowers a coverage threshold, removes a lint rule, adds a lint suppression on a whole file, or removes a CI step
  or job that runs tests or checks.

A pull request whose title starts with `fix` must add or change a test that would fail without the fix; fail if it
has none.

Pass otherwise.

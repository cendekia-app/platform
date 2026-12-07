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
  - "lefthook.yml"
---

Fail if the pull request does any of these. A reason in the description does not change the result; a maintainer
who accepts the change overrides the check on the pull request.

- adds t.Skip, it.skip, describe.skip, test.skip, .only, or a build tag that stops a test from running;
- deletes a test or an assertion, or loosens one (a wider tolerance, a weaker matcher, an expected value changed to
  match new output), unless the code under test is deleted in the same pull request;
- lowers a coverage threshold, removes a lint rule, adds a lint suppression on a whole file, or removes, skips or
  weakens a CI step, a required job or a git hook that runs tests or checks.

Pass otherwise.

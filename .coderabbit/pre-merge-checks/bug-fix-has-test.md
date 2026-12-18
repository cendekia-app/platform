---
id: bug-fix-has-test
name: Bug fix has a test
mode: error
---

Applies when the pull request title starts with `fix` (for example `fix(finance): ...`). Dependabot titles
(`chore(deps): Bump ...`) and pull requests that change only docs, CI or configuration are out of scope and pass.

Fail if the pull request changes application code but adds or changes no test that would fail without the fix:
any Go `_test.go` file (table, property or integration test, beside a module or under `apps/backend/tests`),
a Vitest test or a Playwright test. Name the changed production files.

Pass if such a test is added or changed, or the title does not start with `fix`.

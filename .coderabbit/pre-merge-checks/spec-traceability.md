---
id: spec-traceability
name: Spec and issue traceability
mode: warning
---

Read the pull request description and the changed paths.

Fail if any of these is true:

- The pull request changes code (anything outside docs/, *.md, .github/ and tooling config) and the description has
  no `Closes #n` line naming the issue it finishes. Dependabot pull requests pass.
- The change is lane 2 or 3 (an API contract, a migration, several modules, money, sign-in, permissions, tenant
  isolation, children's data or infra) and the Spec section names no spec and story.
- The Spec section lists an acceptance criterion (AC-nnn) without the test that proves it, or names a test that
  does not exist in the repository.

Pass otherwise.

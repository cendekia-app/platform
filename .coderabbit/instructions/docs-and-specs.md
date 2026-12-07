---
id: docs-and-specs
name: Docs and specs
paths:
  - "docs/**"
  - "*.md"
  - "apps/**/*.md"
  - "packages/**/*.md"
---

- Plain English for docs; plain Indonesian for user-facing copy quoted in specs. Docs never name AI coding tools or
  assistants, and client-facing text never says "pilot" (use "uji coba").
- Specs follow docs/specs/conventions.md: stable FR/BR/NFR/UX/AC IDs that are never reused; every acceptance
  criterion has a `Covers:` line and an observable pass or fail outcome; the Contract section gives each operation's
  method and path in backticks, its permission from the 0005 matrix, idempotency, success and error codes; schemas
  are YAML that parses; every story names the ACs it delivers, its dependencies and its release.
- "Depends on" lists only what must be built first; mutual links go under "Integrates with". Nothing depends on a
  later release.
- A decision that is costly to reverse gets an ADR (`pnpm new:adr`). Product scope and release changes update
  PRD.md and docs/ROADMAP.md in the same pull request.
- Only Fariz approves a spec; flag a spec whose Status changes to Approved in a pull request he did not open.

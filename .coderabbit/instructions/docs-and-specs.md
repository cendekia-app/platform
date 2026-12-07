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
- Specs follow docs/specs/conventions.md. Check a spec against it, and against what a school actually does: the
  treasurer, homeroom teacher, operator, principal and guardian should recognise each flow from their own day.
- A decision that is costly to reverse gets an ADR (`pnpm new:adr`). Product scope and release changes update
  PRD.md and docs/ROADMAP.md in the same pull request.
- Only Fariz approves a spec. Flag every change of a spec's Status to Approved: it may merge only with an approving
  review from Fariz on the pull request, whoever opened it.

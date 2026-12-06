# 0015. oxlint, oxfmt, knip, lefthook and commitlint

- Status: Proposed
- Date: 2026-12-04
- Deciders: Fariz

## Context

Fast feedback matters more than plugin breadth for a small team.

## Decision

- TypeScript lint: **oxlint** with type-aware rules. Format: **oxfmt**, including import and Tailwind class sorting.
- Go: `gofmt`, `goimports` and golangci-lint v2.
- Unused files, exports and dependencies: **knip**. Git hooks: **lefthook**. Commit messages: **commitlint**
  (Conventional Commits), also applied to pull request titles.

## Consequences

- Lint and format of the whole workspace finish in about a second.
- Some ESLint plugins have no oxlint equivalent; those rules are skipped until one exists.

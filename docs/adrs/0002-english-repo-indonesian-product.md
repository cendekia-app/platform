# 0002. English in the repository, Indonesian in the product

- Status: Proposed
- Date: 2026-12-04
- Deciders: Fariz

## Context

The users are Indonesian schools, but the code, tooling, libraries and most references are English.

## Decision

- Everything in the repository is English: code, identifiers, comments, commit messages, pull requests, docs, ADRs,
  test names and CI output.
- Only what end users see is Indonesian: UI copy (Paraglide message catalogs), API problem titles, emails and
  notifications. Domain terms without a good English equivalent (Tabungan, SPP, NISN) keep their Indonesian name.

## Consequences

- Docs and code read consistently, and tools and reviewers work without translation.
- UI strings never live in code; they go through the message catalog, which keeps a later locale possible.

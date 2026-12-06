# 0001. Record architecture decisions as ADRs

- Status: Proposed
- Date: 2026-12-04
- Deciders: Fariz

## Context

Cendekia is built by one developer working with Claude. Reasons behind decisions get lost in chat history unless they
are written down next to the code.

## Decision

- Every decision that is costly to reverse (language, framework, database shape, hosting, a new runtime dependency,
  an API or security boundary) is recorded in `docs/adrs/NNNN-title.md` using `template.md`.
- Claude may write ADRs with status Proposed. Only Fariz changes a status to Accepted.
- An Accepted ADR is not edited in substance. A change is a new ADR that supersedes it, and the old one is marked
  `Superseded by NNNN`.
- `docs/` holds developer documentation only: `adrs/`, `specs/` (feature and system specifications) and `runbooks/`
  (operational procedures). User guides and the API reference live in the separate `docs` repository.

## Consequences

- A new contributor (or agent) can learn why the repository looks the way it does without the original conversations.
- Writing an ADR adds a small cost to each significant change; trivial choices do not get one.

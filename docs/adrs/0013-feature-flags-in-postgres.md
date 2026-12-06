# 0013. Feature flags in PostgreSQL

- Status: Proposed
- Date: 2026-12-04
- Deciders: Fariz

## Context

Features roll out per unit (a school opts in to a module) and must be switchable without a deploy and
without another vendor.

## Decision

- `kernel/flag` owns a `flag.feature_flags` table: `key`, optional `unit_id`, `enabled`.
- A row for a unit overrides the global row (`unit_id IS NULL`); with no row the caller's default wins.
- Keys match a fixed pattern; `UNIQUE NULLS NOT DISTINCT (key, unit_id)` allows one global row per key.

## Consequences

- Flags change with one SQL statement and are covered by integration tests.
- No percentage rollouts or experiments; add a service if that need appears.

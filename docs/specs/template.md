# NNNN. Spec title

Status: Draft
Owner: Fariz
Lane: 3
Release: v0.1.0
Epics: EP-nn
Modules: backend module(s), engine(s), app(s)
Depends on: specs whose contracts this one consumes
Updated: YYYY-MM-DD

## Objective

Who gets what outcome, in one paragraph, and the observable success measure.

## Evidence and assumptions

- Evidence: fact, with its source (contract, PRD, ADR, a school's statement).
- Assumption: hypothesis. If wrong: consequence.

## Non-Goals

- What someone might expect that is deliberately out of scope, and where it lives instead.

## Requirements

- FR-001: When trigger, the system shall observable response.
- FR-002: If unwanted condition, then the system shall safe response.

## Business Rules

- BR-001: An invariant, such as "A homeroom teacher reads only the students of their own class group."

## Quality Requirements

- NFR-001: Characteristic: measurable threshold (set by: who).

## User Experience

- UX-001: Observable behaviour of a screen: states, copy, accessibility.

## Contract

Written to [the conventions](conventions.md#how-a-spec-writes-its-contract): operations, schemas, errors, events,
module contracts.

### Operations (`module`)

| Operation | Method and path | Permission | Idempotency | Success | Errors (codes) | Covers |
| --------- | --------------- | ---------- | ----------- | ------- | -------------- | ------ |

### Schemas

```yaml
components:
  schemas: {}
```

### Errors

| Code | Status | Title (shown to users) | When |
| ---- | ------ | ---------------------- | ---- |

### Events

| Event | Published when | Payload | Consumers |
| ----- | -------------- | ------- | --------- |

### Module contracts

Go signatures this module adds to its `contract.go`, and the contracts it consumes.

## Data

Tables (schema, columns, types, constraints), row-level security, indexes, and the migration plan.

## Behaviour

State machines, flows, jobs and timing, as text or a Mermaid diagram.

## Threat model

Lane 3 only: assets, actors, abuse cases and the control for each.

## Acceptance Criteria

### AC-001: C1 happy path: short name

Covers: FR-001
Given state, when action, then observable result.

### AC-002: C3 permission: short name

Covers: FR-002, BR-001
Given state, when action, then observable result.

## Stories

The issues this spec becomes, in build order. The first is always the contract.

| Story   | Title                  | Delivers       | Depends on | Size |
| ------- | ---------------------- | -------------- | ---------- | ---- |
| ST-nn.0 | Contract: module stubs | Contract       | —          | S    |
| ST-nn.1 | Backend: ...           | AC-001, AC-002 | ST-nn.0    | M    |
| ST-nn.2 | Web: ...               | AC-001, UX-001 | ST-nn.0    | M    |

## Rollout

Flag, entitlement, environments, data migration or backfill, and how to roll back.

## Open Questions

- [BLOCKING] Question that prevents implementation of FR-nnn.
- [NON-BLOCKING] Question. Default assumed: default.

## Changes

- YYYY-MM-DD: what changed and why (after approval, every change is listed here and re-approved).

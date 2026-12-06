# 0008. Clerk for identity only, authorization in the access module

- Status: Proposed
- Date: 2026-12-04
- Deciders: Fariz

## Context

Sign-in (passkeys, Google, email codes) is costly to build and secure. Roles and unit membership are core
domain data that must not be locked into a vendor.

## Decision

- **Clerk** handles sign-in only. The backend verifies the session JWT (`modules/auth`).
- Roles, permissions and unit membership live in the `access` module.
- Clerk user IDs map to an internal user ID; no other module stores Clerk IDs.
- Exam tokens for test takers are issued by the backend, not by Clerk.
- Each environment uses its own Clerk instance (ADR 0011).

## Consequences

- Replacing Clerk touches only `auth` and `access`.
- Locally, an empty `CLERK_SECRET_KEY` disables authentication; deployed environments refuse to start without one.

# 0005. OpenAPI generated from Go code with Huma, linted with vacuum

- Status: Proposed
- Date: 2026-12-04
- Deciders: Fariz

## Context

The Go server and the TypeScript client must agree on every request, response and error, and the contract must not
drift silently.

## Decision

- **Code first.** Each module's operations are declared in Go with
  [Huma](https://github.com/danielgtaylor/huma) in `internal/adapters/http`, over request and response types
  declared next to each operation: plain structs whose tags carry validation and documentation. Huma validates requests against the same schema it documents.
- `api openapi` writes each module's OpenAPI 3.1 `openapi.yaml` (part of the `gen` target). The file is committed, and
  CI fails when it differs from what the code generates, so the contract cannot drift.
- TypeScript: **orval** generates the TanStack Query hooks in `packages/api-client` and the zod schemas in
  `packages/contracts` from those files.
- Errors are RFC 9457 `application/problem+json`, one shape for every error (`app.ProblemDetails`), with
  user-facing titles in Indonesian.
- Lint: **vacuum** (a pinned Go tool in `tools/openapi`) with the recommended and OWASP rulesets on the generated
  files. Rate-limit rules stay off until rate limiting is built.
- This replaces contract-first oapi-codegen: writing YAML and then handlers that implement generated interfaces doubled
  every change, and the YAML could promise validation the handler did not do.

## Consequences

- An API change is one Go edit followed by `pnpm nx run backend:gen`; the TypeScript client changes with it.
- Hand-written types for API payloads are not allowed on the TypeScript side.
- Huma is a dependency of every adapter; domain and use cases never import it (modcheck).

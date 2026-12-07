---
id: contract-change
name: Contract changes declared
mode: error
paths:
  - "apps/backend/**/openapi.yaml"
  - "apps/backend/modules/*/contract.go"
  - "apps/backend/modules/*/events.go"
  - "docs/specs/**"
---

Fail if the pull request removes or renames an HTTP operation, field, enum value or event payload field, makes an
optional request field required, or changes a field's type or meaning, and either:

- the pull request does not carry the `breaking` label, or
- the Risk table's "Breaking API or behaviour change" row does not say what callers must change.

Also fail if `contract.go` or `events.go` changes and the owning spec in docs/specs (its Contract or Events section)
is not changed in the same pull request or linked from the description.

An additive, backward-compatible change passes the first rule; it still fails the second when it changes
`contract.go` or `events.go` without its spec.

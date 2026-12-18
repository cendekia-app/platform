---
id: personal-data
name: Children's personal data
paths:
  - "apps/**"
  - "packages/**"
  - "infra/**"
---

Cendekia holds children's data under Indonesia's personal data protection law (UU PDP).

- Never log, trace, put in an error message or send to error reporting a name, NISN, NIK, phone number, email
  address, address or date of birth. Log IDs instead. `packages/observability` redacts on the frontend; make sure
  new fields go through it.
- Tests, fixtures, seeds, examples and screenshots use synthetic data only. Flag anything that looks like a real
  person's identifier (a 16-digit NIK, a 10-digit NISN, an Indonesian mobile number) even if marked as fake.
- Reads of sensitive data are recorded in the audit log where docs/specs/0009 requires it. Exports and data-subject
  requests follow 0009 and 0021.
- No secrets in code, config or logs. Never read or commit `.env` files.

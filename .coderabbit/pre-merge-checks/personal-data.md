---
id: personal-data-safety
name: Personal data safety
mode: error
paths:
  - "apps/**"
  - "packages/**"
  - "infra/**"
  - "docs/**"
---

Fail if any of these is true, and name the file and line:

- Code logs, traces, includes in an error message, or sends to error reporting a person's name, NISN, NIK, phone
  number, email address, home address or date of birth.
- A test, fixture, seed, example, doc or screenshot contains what looks like a real person's identifier: a 16-digit
  number in NIK shape, a 10-digit NISN, an Indonesian mobile number (08..., +628...), or a real-looking email that is
  not on example.com, example.org or example.test.
- A secret, token, private key or connection string with a password is committed, or a `.env` file is added.

Pass otherwise. Obviously synthetic values (sequential digits, example domains) pass.

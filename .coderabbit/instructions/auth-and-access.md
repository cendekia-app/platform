---
id: auth-and-access
name: Sign-in and permissions
paths:
  - "apps/backend/modules/auth/**"
  - "apps/backend/modules/access/**"
  - "apps/frontend/web/src/**/auth/**"
exclude:
  - "**/*_gen.go"
---

- Every operation checks a permission that exists in the docs/specs/0005 matrix, for the role and the scope the
  matrix gives (unit, homeroom class). A new permission is added to 0005 in the same pull request.
- Treasurer and operator accounts require MFA (docs/specs/0003). Invitation and recovery tokens are single-use,
  expire, and are compared in constant time. Session tokens are short-lived and reused until they expire: every
  request verifies the signature, expiry and audience, never consumes the token.
- Guardian PIN attempts lock after five failures for thirty minutes. PINs and secrets are hashed, never logged.
- Authorization failures never reveal whether a record from another unit exists (404, not 403).
- Changes here are lane 3: point out anything that weakens a check, widens a role, or skips an audit entry.

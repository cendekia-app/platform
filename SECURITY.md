# Security policy

Cendekia stores data about children and their families. Security reports get the highest priority.

## Reporting a vulnerability

Do not open a public issue. Report privately through [GitHub Security Advisories](https://github.com/cendekia-app/platform/security/advisories/new) and include:

- A description of the vulnerability and its impact
- Steps to reproduce
- The affected version or commit

Reports are acknowledged within 2 business days. Fixes for critical vulnerabilities are targeted within 7 days.

## Practices in this repository

- Secrets are never committed: `.env` is git-ignored, gitleaks runs in the pre-commit hook and over the full history
  in CI, and deployed environments read secrets from Google Secret Manager.
- Dependencies: Dependabot (grouped, 7-day cooldown; security updates immediately), `govulncheck`, `pnpm audit`, and
  Trivy on the container image. pnpm refuses versions younger than 3 days.
- GitHub Actions are pinned to commit SHAs, run with read-only permissions by default, do not persist credentials,
  and are audited by actionlint and zizmor.
- Development, staging and production are separated; production runs in its own Google Cloud project and never
  shares data, secrets or identity instances with the others.
- Data is isolated between institutions with row-level security, proven by integration and e2e tests.
- Personal data is filtered out of logs and traces.
- Production images are distroless, pinned by digest, and run as a numeric non-root user.

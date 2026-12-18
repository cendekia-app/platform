---
id: ci-and-infra
name: CI, workflows and infrastructure
paths:
  - ".github/**"
  - "infra/**"
  - "lefthook.yml"
  - ".tool-versions"
  - "**/Dockerfile"
---

- Third-party actions are pinned to a full commit SHA with a version comment. Workflows declare least-privilege
  `permissions` per job, never `write-all`, and never interpolate untrusted input (titles, branch names, bodies)
  into `run:`.
- CI is billed per job minute with per-job rounding: prefer a step in the existing job over a new job, keep caches
  warm, and never add a matrix without a reason. develop → staging → main, with main the most expensive gate.
- No change disables, skips or weakens a check, a required job or a git hook.
- OpenTofu: resources stay in the Singapore region; no public buckets; least-privilege IAM; no secrets in variables
  or state outputs. Nobody runs `tofu apply` from a pull request.
- Container images run as a non-root user from a pinned base image.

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
- CI runs on free runners, at most 20 jobs at once, and people wait for the slowest one (ADR 0016): split a job that is
  the slowest, prefer a step in an existing job otherwise, and keep caches warm. develop → staging → main, with main the most expensive gate.
- No change disables, skips or weakens a check, a required job or a git hook.
- OpenTofu: resources stay in the Singapore region; no public buckets; least-privilege IAM; no secrets in variables
  or state outputs. Nobody runs `tofu apply` from a pull request.
- Container images run as a non-root user from a pinned base image.

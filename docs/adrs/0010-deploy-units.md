# 0010. One image: an api service, an event worker, and jobs

- Status: Proposed
- Date: 2026-12-04
- Deciders: Fariz

## Context

Most work is request-driven. A few tasks run on a schedule (backup, reconciliation, restore drill). Modules also
publish events through an outbox, and something has to deliver them. Polling workers would keep Neon awake and cost
money.

## Decision

- One image holds three binaries built from `apps/backend/cmd/`, each loading every module from `modules/catalog.go`:
  - `/api` (the default entrypoint): the HTTP API, the `api` Cloud Run service. `api openapi <dir>` writes the
    contracts.
  - `/worker`: the outbox relay. It claims undelivered events with `FOR UPDATE SKIP LOCKED`, so several copies can
    run, and dispatches each in its unit's scope.
  - `/job <migrate|backup|reconcile|restore-drill>`: Cloud Run Jobs, the scheduled ones started by Cloud Scheduler.
    Each binary also answers `version`. A binary per unit keeps each process's flags and wiring small, and the boot test
    for each command proves its graph is complete.
- Asynchronous work goes through the `job.Queue` port. Locally it runs in-process; in the cloud it is Cloud Tasks
  pushing to an OIDC-protected internal endpoint of `api`.
- `/health` checks only the process, never the database, so probes do not wake Neon. Cloud Run reserves some paths
  ending in `z`, so `/healthz` is not used.
- A module gets its own service from the same image only when metrics show it needs one.

## Consequences

- The api and the jobs never poll the database. The worker does, once a second while it runs; how it runs in the
  cloud (always on, scaled to zero and woken by Postgres `LISTEN/NOTIFY`, or a frequent scheduled job) is open until
  the first module consumes another's events. Until then it runs only locally (`compose.yaml`).
- Three scheduled jobs fit Cloud Scheduler's free quota for one billing account.

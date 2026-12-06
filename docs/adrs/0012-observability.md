# 0012. Observability with OpenTelemetry and Grafana Cloud only

- Status: Proposed
- Date: 2026-12-04
- Deciders: Fariz

## Context

Running Grafana, Sentry and PostHog from day one would mean three SDKs, three free tiers to watch and three places
personal data could leak, for one developer.

## Decision

- Logs: `log/slog` JSON to stdout, with known personal-data keys redacted (`kernel/obs`).
- Traces: OpenTelemetry (OTLP/HTTP) to Grafana Cloud, off when no endpoint is configured.
- Frontend errors (Grafana Faro), uptime checks on `/health` and on-call come with the observability phase.
- No Sentry and no PostHog. Product analytics waits until there are users to analyse.

## Consequences

- One vendor and one free tier to stay within.
- Error grouping is less polished than Sentry's; revisit if that becomes a real cost.

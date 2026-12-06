# Runbook title

- Purpose: what this procedure achieves, in one sentence
- When to use: the alert, symptom, or schedule that triggers it
- Environments: development | staging | production
- Owner: name
- Last tested: YYYY-MM-DD in staging

## Impact

What users notice while this runs, and how long it usually takes.

## Before you start

- Access needed (Google Cloud project, Neon, Cloudflare, Clerk), and where the credentials live.
- Tools needed (`gcloud`, `tofu`, `psql`) and versions, if they matter.
- Who to tell before starting, and where (status page, school contacts).

## Steps

1. Step, stated as an action.

   ```sh
   command --with <placeholder>
   ```

   Check: what output or dashboard proves this step worked.

2. ...

## Verify

How to confirm the whole procedure succeeded: health checks, a query, a dashboard, or a test request.

## Roll back

How to undo it if a step fails or the result is wrong, and the point after which it can no longer be undone.

## Escalation

Who to contact if this does not work, and which vendor support to open (with the account or project ID to quote).

## References

Related ADRs, specs, dashboards, and alerts.

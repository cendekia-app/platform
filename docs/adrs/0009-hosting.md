# 0009. Hosting on Cloud Run, Neon and Cloudflare in Singapore

- Status: Proposed
- Date: 2026-12-04
- Deciders: Fariz

## Context

The target is close to US$0 a month in the first year, managed services rather than a VPS, and data close to
Indonesia. Cendekia is a private-scope PSE, so storage in Singapore is allowed.

## Decision

- Backend: **Google Cloud Run** in `asia-southeast1`, request-based billing, scale to zero.
- Database: **Neon** PostgreSQL in Singapore (pooled endpoint), one Neon project per environment.
- Files and backups: **Cloudflare R2**. Web app hosting, DNS, WAF, Turnstile and Access: **Cloudflare**.
- Secrets: Google Secret Manager, mounted as environment variables by Cloud Run.
- Infrastructure is code: **OpenTofu** in `infra/`, state in GCS with client-side encryption.

## Consequences

- Cold starts of both Cloud Run and Neon are accepted in the first year.
- Neon Free has no SLA; a quota alert and a tested backup and restore are required before real data arrives.

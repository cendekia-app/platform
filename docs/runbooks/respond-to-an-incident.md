# Respond to an incident

- Purpose: contain an incident, keep evidence, and tell the right people on time
- When to use: any `critical` or `major` event, a paging alert without its own runbook, or a suspected leak of personal data
- Environments: production (rehearse in staging)
- Owner: the incident lead
- Last tested: not yet

The console incident register is not built yet: its operations answer 501. Until it ships, keep the register in the
restricted incident record, with the same fields. No alert watches the deadlines before then, so set the reminders in
step 3 by hand.

## Impact

Depends on the incident. Containment can close sign-in or a module for a unit; say so to the school before you do it
unless waiting would expose more data.

## Before you start

- Name one incident lead. The lead decides and keeps the clock; someone else, if available, does the technical work.
- The restricted incident record holds the contact list: Cendekia duty officer, backup, and the owner; and for each
  foundation its verified contact, board members, and whoever answers for personal data there. Names and numbers stay
  in that record, never in this repository. **If the list is empty or older than 90 days, fix that before go-live.**
- Access: console, Google Cloud project `cendekia-prod`, Neon project `cendekia-production`, Cloudflare, Clerk.

## Severity

| Severity   | Meaning                                                                                                              | Start work       |
| ---------- | -------------------------------------------------------------------------------------------------------------------- | ---------------- |
| `critical` | Suspected personal data breach, data loss, or sign-in, deposit, handover or daily close down for all users of a unit | At once          |
| `major`    | A flow degraded for some users, a failed backup or restore drill, a reconcile difference                             | Same day         |
| `minor`    | Anything else that needs follow-up                                                                                   | Next working day |

When unsure between two levels, take the higher one. Lower it later with a reason.

## Steps

1. Open a record: time detected, who noticed (role only), what is seen, affected units, severity, incident lead. Write
   counts and categories, never names or identifiers.

   Check: the record has a detection time and a lead.

2. Ask one question first: **could anyone have seen, changed, copied or lost personal data they should not have?**
   If the answer is yes or unknown, set severity `critical` and mark it a suspected breach.

3. For a suspected breach, record the time Cendekia became aware. That time never changes afterwards, even if the
   incident is reclassified. Set two reminders from it: 20 hours (escalate) and 24 hours (foundation notice due). Then
   start [Send a breach notice](send-a-breach-notice.md) alongside the steps below; do not wait for the cause.

   Check: the awareness time and both reminders are in the record.

4. Keep evidence before changing anything: export the relevant log window, note the serving revision, and record the
   request IDs involved.

   ```sh
   gcloud run revisions list --service cendekia-production-api --region asia-southeast1 --project cendekia-prod
   ```

   Check: the export is in the restricted record and opens.

5. Contain with the smallest action that stops the harm.

   | Situation                                | Action                                                                              |
   | ---------------------------------------- | ----------------------------------------------------------------------------------- |
   | Started with a release                   | [Roll back a release](roll-back-a-release.md)                                       |
   | One account misused                      | End its sessions and suspend its membership                                         |
   | A console account misused                | [Remove console membership](seed-console-membership.md) and its Cloudflare Access   |
   | One module exposes data or corrupts work | Deactivate that module for the affected units in the console                        |
   | A secret leaked                          | Rotate it at its provider, then deploy the new version; do not only delete the copy |
   | Ledger difference                        | [Investigate a ledger difference](ledger-difference.md); never edit ledger rows     |
   | Data lost                                | Stop writes to the affected area, then ask the owner to approve a restore           |

   Check: repeat what showed the problem and confirm it no longer happens. For a leak, confirm with a second account.

6. Tell the affected schools through the agreed channel what does not work, what they can do meanwhile (for cash: a
   paper list, entered later), and when you will write again. Keep that promise even when nothing has changed.

7. Fix the cause through the normal path: failing test, review, release. An urgent fix branches from `main`.

## Verify

- The original symptom is gone in production, checked by someone other than the person who fixed it.
- `GET /health` returns 200 and `GET /version` shows the expected version.
- If money was involved, a new reconcile run for each affected unit ends with zero differences.
- Every required notice is recorded as delivered. An incident stays open while one is missing.

## Roll back

Undo containment in reverse order once the fix is verified: restore the module, then the membership, then traffic. A
rotated secret is never put back. Each undo gets a time in the record.

## Afterwards

Within five working days write down what happened, why it was not caught sooner, and at most three changes, each as an
issue. Describe the system's failure, not a person's. Add any step that had to be improvised to the matching runbook.

## Escalation

- No lead within 15 minutes of a `critical` page: the backup takes the lead and tells the owner.
- 20 hours after awareness without a delivered foundation notice: call the owner. This clock is Cendekia's.
- 68 hours after the foundation became aware without all its notices delivered: call the foundation's contact and the
  owner. This clock is the foundation's, and is tracked separately.
- Vendor faults: open a ticket with Google Cloud, Neon, Cloudflare or Clerk and quote the project ID.

## References

[Service levels and severity](../specs/0002-core-platform-for-the-pilot.md) (FR-023, FR-030, FR-031) ·
[Audit and privacy](../specs/0009-audit-and-privacy.md) (FR-027 to FR-029)

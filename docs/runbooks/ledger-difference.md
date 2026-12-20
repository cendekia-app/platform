# Investigate a ledger difference

Use this procedure when the nightly ledger job reports a difference or fails in development, staging or production.
The finance on-call engineer owns the investigation. Staging rehearsal is pending.

## Impact

A difference prevents the affected unit from locking its day close until a clean reconciliation. A failed check
cannot clear that block. Other units can close and ordinary postings remain available.

## Before you start

Confirm the environment, unit ID and alert time. Use an approved console staff account in that environment.
Keep identifiers and evidence inside the restricted incident record. Never copy student details or credentials.

## Steps

1. Open `/reconciliation-runs` in the console. Filter by the affected unit, leaving all outcomes visible.
2. Match the timestamp and unit to the alert. Expand the row and record the check, affected IDs, expected and
   actual amounts. If the console flags an out-of-range amount, record the affected IDs and escalate for exact
   replay. Both amounts are withheld in that case. The total includes differences beyond the first 100 displayed.
3. For a failed check, give the error class and last successful timestamp to the job operator. For a difference,
   give the evidence to the finance on-call engineer for a replay against the same unit and investigation of the
   posting source. Never change a ledger row or manually clear the close block.
4. Have the operator verify the remedy in staging and arrange an approved reconciliation in the affected
   environment. Financial corrections require the authorized reversing-entry workflow.

## Verify

Refresh the unit history. Require a newer successful run with zero differences and a matching school summary.
A failed run or an empty list leaves the incident open.

## Roll back

These steps are read-only. If a deployment caused the discrepancy, escalate to the release owner for an approved
rollback. Preserve all postings and rerun the checks.

## Escalation

Escalate missing runs, repeated failures, unexplained differences or out-of-range amounts to the finance on-call
engineer and incident lead. Notify the unit through its approved support channel.

## References

[Ledger reconciliation](../specs/0011-ledger-engine.md)

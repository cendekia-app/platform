# Resolve blocked custody

Use this procedure when a handover would credit a frozen or closed savings account and the server returns HTTP 422. The treasurer owns the reconciliation. The principal owns account decisions. This procedure applies in every environment. Automated tests cover rejection with synthetic data. The recovery steps have not been rehearsed in staging.

## Secure the cash

1. Keep the cash with its recorded holder under the school's custody controls. Reconcile the envelope and original slips with the holder. Keep the expected total away from anyone who may recount.
2. Reload the handover and check the receipts. The rejected transaction rolls back the count, transfer and credits together. If a receipt shows a posted credit or the state changed unexpectedly, stop and [investigate the ledger difference](ledger-difference.md) before retrying.
3. Confirm the affected account's status with the principal through the authorized account view. Keep the handover pending while the restriction remains. This can delay daily close.

## Resolve the restriction

- **Frozen account.** The principal must resolve the reason for the freeze and authorize reactivation through the normal account process. Verify the account is active before retrying.
- **Closed account.** Closure is final. Keep the cash and slips in custody and escalate to the principal and finance support for an authorized remedy. Provide the unit, handover reference, business date and error code through the approved support channel. Omit student details. There is no automatic retry path for a closed account.

Never redirect a deposit, change a count to force agreement, edit the database or bypass a lock.

## Retry and verify

Once every affected account can accept credits, have an authorized counter distinct from both the holder and creator reload the current version and submit an independent physical count. Follow the discrepancy procedure if the count differs. For a match, verify one transfer to the safe and one credit per pending line against the receipts. If the original day is locked, check the current open day's journals for the original business date.

If the response is lost, reload before taking further action. Stop if the result is uncertain. Escalate an incorrect posting for a documented reversal under the [custody and daily close rules](../specs/0012-cash-custody-and-daily-close.md). Never remove posted entries.

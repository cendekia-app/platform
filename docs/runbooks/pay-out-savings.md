# Pay out savings on the payout day

- Purpose: hand the savings of whole classes back to guardians, and those of pupils who left, with nothing lost or paid twice
- When to use: before a planned payout day, and when a school says a pupil is missing from the list
- Environments: development | staging | production
- Owner: finance on-call
- Last tested: not yet in staging

## Impact

Paying takes the whole balance of a pupil. Other pupils can deposit and withdraw as usual. The daily close of the day
expects the cash that was handed out.

## Before you start

- The unit has an active finance module and the flag `finance.payout`. It is off by default.
- One treasurer to plan and a principal who did not plan to approve.
- Every guardian who will come has a PIN and a verified link to the pupil.
- Enough cash in the safe, or with the tellers who will pay.

## Steps

1. A week ahead, the treasurer opens **Pembagian Tabungan**, picks **Rencanakan pembagian**, the day and the classes.

   Check: the plan shows **Menunggu**. A class with an unfinished payout is left out, and the form says how many.

2. The principal opens the plan and picks **Setujui**, or **Kembalikan** with a reason.

   Check: the plan shows **Berjalan**. The amount is the balance of today and may still change until the day.

3. The day before, count the deposits that still wait in **Serah Terima**, and settle requests that wait for a guardian's
   PIN. Each of them blocks its pupil.

   Check: no row under **Siap dibayar** says **Setoran menunggu**, **Menunggu wali** or **Rekening dibekukan** without a
   known reason. The rows of a class appear on the day itself.

4. On the day, pick the pupil, check the guardian, and hand the device over for the PIN. Hand out the cash and the receipt
   after **Tabungan dibayarkan**.

   Check: the pupil moves to **Sudah dibayar** with a receipt number.

5. If the connection drops while paying, use the check on the screen before anything else. The same payment sent again is
   recorded once.

6. When the last guardian has left, the treasurer picks **Akhiri pembagian**.

   Check: the dialog names the money nobody collected. That money stays in the pupils' savings accounts. A guardian who
   comes later uses a withdrawal or a new payout.

7. Close the day as usual.

   Check: the counted cash matches and no difference is open.

## Pupils who left

A pupil who graduates, leaves or moves to another school appears under **Murid yang sudah keluar** from the day the
change takes effect. An empty account closes by itself. The worker looks for changes dated ahead every five minutes.

When such a pupil is missing:

1. Check in **Murid** that the status changed and that its date has come.
2. Check that the savings account is not already closed. A closed account has nothing left to pay.
3. Look for `leaver sweep failed` in the worker's logs, and for a dead-lettered event of `finance.savings_leaver`. Follow
   [Replay a dead-lettered event](replay-a-dead-lettered-event.md) for the second.

A pupil who left before the school got this feature is not listed: the list starts from the status change that finance
received. Have the school's operator reinstate the pupil and record the leaving again.

## Verify

For each class, **Sudah dibayar** plus **Belum dibayar** equals the balance before the day, apart from deposits and
withdrawals of the day itself. The nightly ledger check of the unit shows no difference.

## Roll back

- A plan nobody was paid from can be cancelled with **Batalkan pembagian**. No balance changes.
- A payment cannot be cancelled or deleted. If the wrong person received the money, keep the receipt and tell the
  finance on-call before the day closes.
- Switching `finance.payout` off hides the pages. Payments already made stay in the ledger.

## Escalation

The finance on-call engineer. Give the unit ID, the day and the receipt numbers. Never send names or balances.

## References

[0029 Savings payout](../specs/0029-savings-payout.md), [Investigate a ledger difference](ledger-difference.md)

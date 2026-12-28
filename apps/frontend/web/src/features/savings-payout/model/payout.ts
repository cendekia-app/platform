import type {
  DuePayout,
  DuePayoutBlocked,
  Payout,
  PayoutBatch,
  PayoutBatchStatus,
} from "@cendekia/api-client/finance";
import { m } from "@cendekia/i18n/messages";
import type { BadgeTone } from "@cendekia/ui/components/badge";

import type { DeskRequest } from "~/components/desk/desk-request";

export type Access = {
  plan: boolean;
  /** Approve a planned day or send it back. */
  approve: boolean;
  cancel: boolean;
  /** End an open day. */
  close: boolean;
  pay: boolean;
};

export const statuses: Record<PayoutBatchStatus, { label: () => string; tone: BadgeTone }> = {
  waiting: { label: m.payout_state_waiting, tone: "warning" },
  open: { label: m.payout_state_open, tone: "success" },
  closed: { label: m.payout_state_closed, tone: "neutral" },
  rejected: { label: m.payout_state_rejected, tone: "danger" },
  cancelled: { label: m.payout_state_cancelled, tone: "neutral" },
};

export const reasons: Record<DuePayout["reason"], () => string> = {
  scheduled: m.payout_reason_scheduled,
  graduated: m.payout_reason_graduated,
  withdrawn: m.payout_reason_withdrawn,
  transferred_out: m.payout_reason_transferred_out,
};

export const blocks: Record<DuePayoutBlocked, { short: () => string; full: () => string }> = {
  "account-frozen": { short: m.payout_block_frozen, full: m.payout_block_frozen_full },
  "debit-pending": { short: m.payout_block_debit, full: m.payout_block_debit_full },
  "deposit-pending": { short: m.payout_block_deposit, full: m.payout_block_deposit_full },
};

export const unfinished = (batch: Pick<PayoutBatch, "status">) =>
  batch.status === "waiting" || batch.status === "open";

/** Unfinished days first, the nearest one on top; finished days follow, newest first. */
export function inOrder(batches: readonly PayoutBatch[]): PayoutBatch[] {
  return batches.toSorted((a, b) => {
    if (unfinished(a) !== unfinished(b)) return unfinished(a) ? -1 : 1;
    return unfinished(a) ? a.payOn.localeCompare(b.payOn) : b.payOn.localeCompare(a.payOn);
  });
}

export function totals(classes: PayoutBatch["classes"]) {
  const sum = { paidCount: 0, paidAmount: 0, remainingCount: 0, remainingAmount: 0 };
  for (const row of classes) {
    sum.paidCount += row.paidCount;
    sum.paidAmount += row.paidAmount;
    sum.remainingCount += row.remainingCount;
    sum.remainingAmount += row.remainingAmount;
  }
  return sum;
}

/** What this person may do with a day as it stands. The server checks each again. */
export function movesOf(batch: PayoutBatch, can: Access) {
  const waiting = batch.status === "waiting";
  const open = batch.status === "open";
  return {
    decide: can.approve && waiting && batch.requestedByYou !== true,
    cancel: can.cancel && (waiting || (open && totals(batch.classes).paidCount === 0)),
    close: can.close && open,
  };
}

/** The classes an unfinished day already holds; they cannot be planned again. */
export const busyClasses = (batches: readonly PayoutBatch[]) =>
  new Set(
    batches.filter(unfinished).flatMap((batch) => batch.classes.map((row) => row.classGroupId)),
  );

/** The payment of this very line: one per day for a class, or the one that closed a leaver's account. */
export function paymentOf(due: DuePayout, payments: readonly Payout[]): Payout | undefined {
  return payments.find(
    (payment) =>
      payment.accountId === due.accountId &&
      payment.batchId === due.batchId &&
      (due.batchId !== undefined || payment.postingDate >= (due.leftOn ?? "")),
  );
}

/** The line as the shared PIN dialog reads it. */
export function deskRequest(due: DuePayout, payment?: Payout): DeskRequest {
  return {
    kind: "withdrawal",
    id: due.accountId,
    studentId: due.studentId,
    accountId: due.accountId,
    student: due.studentName ?? "",
    className: due.className ?? null,
    amount: due.amount,
    balance: due.amount,
    purpose: null,
    sourceLabel: null,
    requester: null,
    requestedByViewer: false,
    requestedAt: "",
    expiresAt: "",
    status: payment ? "approved" : "pending",
    receiptNumber: payment?.receiptNumber ?? null,
    note: null,
    cancelReason: null,
    version: 1,
  };
}

import { ApiError } from "@cendekia/api-client";
import type { CollectiveDeposit } from "@cendekia/api-client/finance";
import { m } from "@cendekia/i18n/messages";

import type { SavingsAccountOption } from "./savings-repository";

/**
 * What the receipt says about the deposit that the server's answer does not: the class and the student names, read at
 * the moment of submission. Switching the class afterwards, or a student moving classes, never changes a receipt
 * that was already recorded.
 */
export type ReceiptIdentity = {
  className: string | null;
  /** Student name by savings account ID, for the accounts of the lines that were sent. */
  students: ReadonlyMap<string, string>;
};

export function captureIdentity(
  className: string | null,
  accounts: readonly SavingsAccountOption[],
  accountIds: readonly string[],
): ReceiptIdentity {
  const sent = new Set(accountIds);
  return {
    className,
    students: new Map(accounts.filter((a) => sent.has(a.id)).map((a) => [a.id, a.studentName])),
  };
}

/** A short code to read out or find a deposit by: the server gives no deposit number, so it is its ID's first group. */
export function depositCode(deposit: Pick<CollectiveDeposit, "id">): string {
  return deposit.id.split("-")[0]!.toUpperCase();
}

/** The student's name for a line, or a neutral label when the account was not in the list at submission. */
export function studentName(identity: ReceiptIdentity, accountId: string): string {
  return identity.students.get(accountId) ?? m.deposit_receipt_student_unknown();
}

/** What to tell the person when the receipt PDF could not be fetched, in plain Indonesian. */
export function receiptProblemOf(error: unknown): string {
  if (error instanceof ApiError) {
    if (error.status === 403) return m.deposit_receipt_forbidden();
    if (error.status === 404) return m.deposit_receipt_missing();
    if (error.status === 501) return m.deposit_receipt_unavailable();
  }
  return m.deposit_receipt_failed();
}

import type { FeeInvoice, FeePaymentSessionPupil } from "@cendekia/api-client/finance";

/** The most bills one payment may settle for a pupil. */
export const mostBills = 12;

export type Bill = Pick<FeeInvoice, "id" | "balance" | "overdueDays" | "dueOn">;
/** What the cashier changed, by bill: an amount, or null for a bill left out. The others keep their suggested amount. */
export type Edits = Readonly<Record<string, number | null>>;

/** The bills being paid and how much of each. Overdue ones are suggested in full, or the oldest one when none is late. */
export function amounts(bills: readonly Bill[], edits: Edits): Record<string, number> {
  const late = bills.filter(({ overdueDays }) => overdueDays > 0).slice(0, mostBills);
  const suggested = new Set((late.length ? late : bills.slice(0, 1)).map(({ id }) => id));
  return Object.fromEntries(
    bills.flatMap(({ id, balance }) => {
      const edit = edits[id];
      const amount = edit === undefined ? (suggested.has(id) ? balance : null) : edit;
      return amount === null ? [] : [[id, amount]];
    }),
  );
}
/** Edits for a fixed amount: nothing is suggested, only the bills the cashier picked count. */
export const pickedOnly = (bills: readonly Bill[], edits: Edits): Edits =>
  Object.fromEntries(bills.map(({ id }) => [id, edits[id] ?? null]));
export const sum = (values: Iterable<number>) => {
  let total = 0;
  for (const value of values) total += value;
  return total;
};

export type Line = { studentId: string; bills: readonly Bill[]; edits: Edits };
/** One entry per pupil who pays something, each split adding up to that pupil's own total. */
export function split(lines: readonly Line[]): FeePaymentSessionPupil[] {
  return lines.flatMap(({ studentId, bills, edits }) => {
    const allocations = Object.entries(amounts(bills, edits))
      .filter(([, amount]) => amount > 0)
      .map(([feeInvoiceId, amount]) => ({ feeInvoiceId, amount }));
    return allocations.length
      ? [{ studentId, amount: sum(allocations.map(({ amount }) => amount)), allocations }]
      : [];
  });
}
/** False while a picked bill has no amount or too much, or one pupil settles too many bills at once. */
export function fits(lines: readonly Line[]) {
  return lines.every(({ bills, edits }) => {
    const paid = amounts(bills, edits);
    return (
      bills.every(({ id, balance }) => {
        const amount = paid[id];
        return amount === undefined || (amount > 0 && amount <= balance);
      }) && Object.keys(paid).length <= mostBills
    );
  });
}

/** A file number as the school writes it, "012/SK/2026", in the letters the record accepts. */
export const reference = (text: string) =>
  text
    .trim()
    .replaceAll(/[^A-Za-z0-9_-]+/g, "-")
    .replaceAll(/^-+|-+$/g, "")
    .slice(0, 64);

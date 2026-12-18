export const LEDGER_KINDS = [
  "handover",
  "deposit",
  "spend",
  "withdrawal",
  "bank",
  "reversal",
] as const;

export type LedgerKind = (typeof LEDGER_KINDS)[number];

export type LedgerEntry = {
  id: string;
  at: string;
  day: string;
  isToday: boolean;
  title: string;
  detail: string;
  kind: LedgerKind;
  /** Signed integer rupiah; positive for inflow, negative for outflow. */
  amount: number;
  by: string;
  account: string;
  reversesId?: string;
};

export type DailyFlowPoint = {
  date: string;
  label: string;
  moneyIn: number;
  moneyOut: number;
  spend: number;
};

export type BankDepositSummary = {
  amount: number;
  account: string;
  at: string;
};

export interface LedgerRepository {
  period: string;
  bankDeposit: BankDepositSummary;
  dailyFlow: DailyFlowPoint[];
  list(): LedgerEntry[];
  reverse(entryId: string, reason: string, by: string): LedgerEntry[];
}

export type TodaySummary = {
  inflow: number;
  outflow: number;
  spent: number;
};

/** Sums integer rupiah amounts safely; ignores non-integer values. */
export function sumRupiah(values: readonly number[]): number {
  let total = 0;
  for (const v of values) {
    if (Number.isSafeInteger(v)) total += v;
  }
  return total;
}

/** Computes today's inflow, cash withdrawals, and school spending totals in integer rupiah. */
export function summarizeToday(entries: readonly LedgerEntry[]): TodaySummary {
  const today = entries.filter((e) => e.isToday);
  return {
    inflow: sumRupiah(today.filter((e) => e.amount > 0).map((e) => e.amount)),
    outflow: sumRupiah(today.filter((e) => e.kind === "withdrawal").map((e) => -e.amount)),
    spent: sumRupiah(today.filter((e) => e.kind === "spend").map((e) => -e.amount)),
  };
}

/** Finds the reversing entry for a given original entry ID, if one exists. */
export function findReversalFor(
  entries: readonly LedgerEntry[],
  entryId: string,
): LedgerEntry | undefined {
  return entries.find((e) => e.reversesId === entryId);
}

/** An entry may be reversed only once, and a reversing entry cannot itself be reversed. */
export function canReverseEntry(entries: readonly LedgerEntry[], entry: LedgerEntry): boolean {
  if (entry.kind === "reversal" || entry.reversesId) return false;
  if (!Number.isSafeInteger(entry.amount) || entry.amount === 0) return false;
  return !findReversalFor(entries, entry.id);
}

/**
 * Appends a reversing entry referencing `entryId` with the exact negated integer rupiah amount.
 * Existing entries are never mutated or removed.
 */
export function appendReversalEntry(
  entries: readonly LedgerEntry[],
  entryId: string,
  reason: string,
  by: string,
  meta: { title: string; day: string; at: string },
): LedgerEntry[] {
  const trimmedReason = reason.trim();
  if (!trimmedReason) return [...entries];
  const target = entries.find((e) => e.id === entryId);
  if (!target || !canReverseEntry(entries, target)) return [...entries];
  const reversalCount = entries.filter((e) => e.kind === "reversal").length;
  const reversal: LedgerEntry = {
    id: `RV-${String(2300 + reversalCount + 1)}`,
    at: meta.at,
    day: meta.day,
    isToday: true,
    title: meta.title,
    detail: `${target.id} · ${trimmedReason}`,
    kind: "reversal",
    amount: -target.amount,
    by: by.trim() || target.by,
    account: target.account,
    reversesId: target.id,
  };
  return [reversal, ...entries];
}

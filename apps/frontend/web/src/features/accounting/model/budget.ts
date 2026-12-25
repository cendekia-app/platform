import type { BookAccount, BookBudget, PlannedAmount } from "@cendekia/api-client/accounting";
import { m } from "@cendekia/i18n/messages";

import { sumRupiah } from "~/lib/rupiah";
import type { ExportTable } from "~/lib/spreadsheet";

import { kindLabel } from "./words";

export type BudgetRow = { account: BookAccount; planned: number; actual: number };
export type BudgetGroup = {
  kind: "income" | "expense";
  rows: BudgetRow[];
  planned: number;
  actual: number;
};
/** Amounts typed but not saved yet, by account. */
export type BudgetDraft = Readonly<Record<string, number>>;

export function budgetGroups(
  accounts: readonly BookAccount[],
  budget: BookBudget,
  draft: BudgetDraft = {},
): BudgetGroup[] {
  const planned = new Map(budget.planned.map(({ accountId, amount }) => [accountId, amount]));
  const actual = new Map(budget.actual.map(({ accountId, amount }) => [accountId, amount]));
  return (["income", "expense"] as const).map((kind) => {
    const rows = accounts
      .filter((account) => account.kind === kind)
      .map((account) => ({
        account,
        planned: draft[account.id] ?? planned.get(account.id) ?? 0,
        actual: actual.get(account.id) ?? 0,
      }))
      // An archived account stays only where it still has something to tell.
      .filter((row) => !row.account.archived || row.planned || row.actual);
    return {
      kind,
      rows,
      planned: sumRupiah(rows.map((row) => row.planned)),
      actual: sumRupiah(rows.map((row) => row.actual)),
    };
  });
}

export const plannedAmounts = (groups: readonly BudgetGroup[]): PlannedAmount[] =>
  groups.flatMap(({ rows }) =>
    rows
      .filter(({ planned }) => planned > 0)
      .map(({ account, planned }) => ({ accountId: account.id, amount: planned })),
  );

/** How much of the plan is used, in whole percent; undefined without a plan. */
export const used = ({ planned, actual }: { planned: number; actual: number }) =>
  planned > 0 ? Math.max(0, Math.round((actual / planned) * 100)) : undefined;

/** Spending over the plan needs someone; earning more than planned does not. */
export const overspent = (kind: BudgetGroup["kind"], { planned, actual }: BudgetRow) =>
  kind === "expense" && planned > 0 && actual > planned;

export const budgetTable = (groups: readonly BudgetGroup[]): ExportTable => ({
  header: [
    m.acc_code(),
    m.acc_account(),
    m.acc_line_kind(),
    m.acc_planned(),
    m.acc_actual(),
    m.acc_left(),
  ],
  rows: groups.flatMap(({ kind, rows }) =>
    rows.map(({ account, planned, actual }) => [
      account.code,
      account.name,
      kindLabel[kind](),
      planned,
      actual,
      planned - actual,
    ]),
  ),
  text: [0],
});

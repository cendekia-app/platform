import type { BookAccount, BookEntryLine, BookFund } from "@cendekia/api-client/accounting";
import { m } from "@cendekia/i18n/messages";

import { sumRupiah } from "~/lib/rupiah";

type Rule = (account: BookAccount) => boolean;
export const cash: Rule = ({ line }) => line === "cash";
const owed: Rule = ({ kind }) => kind === "liability";
/** Things money buys: equipment, supplies, an investment. */
const bought: Rule = ({ kind, line }) =>
  kind === "asset" && line !== "cash" && line !== "receivable";
const either =
  (...rules: Rule[]): Rule =>
  (account) =>
    rules.some((rule) => rule(account));

type Side = { label: () => string; takes: Rule };

/** Everyday entries: an amount goes from one account to another. A new kind is one more row here. */
export const moves = {
  expense: {
    label: m.acc_expense,
    to: { label: m.acc_expense_for, takes: either(({ kind }) => kind === "expense", bought, owed) },
    from: { label: m.acc_expense_from, takes: cash },
  },
  income: {
    label: m.acc_income,
    to: { label: m.acc_income_into, takes: cash },
    from: {
      label: m.acc_income_of,
      takes: either(({ kind }) => kind === "income", owed, bought),
    },
  },
  transfer: {
    label: m.acc_transfer,
    to: { label: m.acc_transfer_to, takes: cash },
    from: { label: m.acc_transfer_from, takes: cash },
  },
} satisfies Record<string, { label: () => string; to: Side; from: Side }>;
export type Move = keyof typeof moves;
export const moveKinds = Object.keys(moves) as Move[];

/** Accounts a person may post on; finance fills the others alone. */
export const usable = (accounts: readonly BookAccount[]) =>
  accounts.filter(({ locked, archived }) => !locked && !archived);

export const accountOptions = (accounts: readonly BookAccount[]) =>
  accounts.map(({ id, name, code }) => ({ value: id, label: name, hint: code }));

export const moveLines = (to: string, from: string, fundId: string, amount: number) =>
  [
    { accountId: to, fundId, amount },
    { accountId: from, fundId, amount: -amount },
  ] satisfies BookEntryLine[];

export type DraftSide = "debit" | "credit";
export type DraftLine = {
  key: string;
  accountId: string;
  fundId: string;
  side: DraftSide;
  amount: number;
};
export const emptyLine = (fundId: string, side: DraftSide): DraftLine => ({
  key: crypto.randomUUID(),
  accountId: "",
  fundId,
  side,
  amount: 0,
});

export const isComplete = ({ accountId, fundId, amount }: DraftLine) =>
  !!accountId && !!fundId && amount > 0;

export const draftLines = (drafts: readonly DraftLine[]): BookEntryLine[] =>
  drafts.map(({ accountId, fundId, side, amount }) => ({
    accountId,
    fundId,
    amount: side === "debit" ? amount : -amount,
  }));

/** The sums of both sides, from drafts or from recorded lines. */
export const sides = (lines: readonly Pick<BookEntryLine, "amount">[]) => ({
  debit: sumRupiah(lines.map(({ amount }) => Math.max(amount, 0))),
  credit: sumRupiah(lines.map(({ amount }) => Math.max(-amount, 0))),
});

/** The side on which an account usually grows. */
export const normalSide = ({ kind }: BookAccount): DraftSide =>
  kind === "asset" || kind === "expense" ? "debit" : "credit";

/** What the school owned or owed before the books. Finance knows its own balances. */
export const forOpening = (accounts: readonly BookAccount[]) =>
  usable(accounts).filter(
    ({ kind, fromFinance }) => !fromFinance && (kind === "asset" || kind === "liability"),
  );

export const generalFund = (funds: readonly BookFund[]) =>
  funds.find(({ general }) => general)?.id ?? "";

/** "Kas kecil → Pemeliharaan": where an entry took money from and what it was for. */
export function route(
  lines: readonly BookEntryLine[],
  nameOf: (accountId: string) => string,
): string {
  const names = (wanted: (amount: number) => boolean) => {
    const found = [
      ...new Set(lines.filter(({ amount }) => wanted(amount)).map((line) => line.accountId)),
    ];
    const [first, ...rest] = found;
    if (!first) return "–";
    return rest.length
      ? m.acc_and_more({ name: nameOf(first), count: rest.length })
      : nameOf(first);
  };
  return `${names((amount) => amount < 0)} → ${names((amount) => amount > 0)}`;
}

import type { AccountLedger, BookEntry, Books } from "@cendekia/api-client/accounting";
import { m } from "@cendekia/i18n/messages";

import type { ExportTable } from "~/lib/spreadsheet";

import { sourceLabel } from "./words";

const short = new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short", timeZone: "UTC" });
/** "14 Feb": the month of the page already says the year. */
export const shortDay = (iso: string) => short.format(new Date(iso));

type Row = AccountLedger["rows"][number];
/** What a row is about: the words the school typed, or what finance did. */
export const rowText = ({ memo, source }: Pick<Row, "memo" | "source">) =>
  source ? sourceLabel(source) : memo;

/** One spreadsheet row for each line, with the columns accountants keep. */
export const entryTable = (
  entries: readonly BookEntry[],
  { accounts, funds }: Pick<Books, "accounts" | "funds">,
): ExportTable => {
  const accountOf = new Map(accounts.map((one) => [one.id, one]));
  const fundOf = new Map(funds.map((one) => [one.id, one.name]));
  return {
    header: [
      m.acc_day(),
      m.acc_number(),
      m.acc_memo(),
      m.acc_proof(),
      m.acc_code(),
      m.acc_account(),
      m.acc_fund(),
      m.acc_debit(),
      m.acc_credit(),
    ],
    rows: entries.flatMap((entry) =>
      entry.lines.map(({ accountId, fundId, amount }) => [
        entry.day,
        entry.number,
        entry.memo,
        entry.proof,
        accountOf.get(accountId)?.code ?? "",
        accountOf.get(accountId)?.name ?? "",
        fundOf.get(fundId) ?? "",
        Math.max(amount, 0),
        Math.max(-amount, 0),
      ]),
    ),
    text: [4],
  };
};

export const ledgerTable = ({ rows, start, from }: AccountLedger): ExportTable => ({
  header: [
    m.acc_day(),
    m.acc_number(),
    m.acc_memo(),
    m.acc_debit(),
    m.acc_credit(),
    m.acc_balance(),
  ],
  rows: [
    [from, "", m.acc_balance_start(), 0, 0, start],
    ...rows.map((row) => [
      row.day,
      row.number,
      rowText(row),
      Math.max(row.amount, 0),
      Math.max(-row.amount, 0),
      row.balance,
    ]),
  ],
});

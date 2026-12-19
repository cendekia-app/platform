import { formatDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { getLocale } from "@cendekia/i18n/runtime";

import { printTable } from "~/components/data-transfer/export-menu";

import type { AccountMovement, AccountRecord } from "../model/savings-accounts-repository";
import { formatSignedRupiah } from "./account-status-badge";

export function accountDate(day: string) {
  if (day === "today") return m.savings_movement_today();
  if (day === "—") return day;
  const locale = getLocale();
  if (locale === "id") return formatDate(new Date(day), { month: "short" });
  return new Intl.DateTimeFormat(locale, { dateStyle: "medium", timeZone: "UTC" }).format(
    new Date(day),
  );
}

const titles = {
  deposit: m.savings_movement_deposit,
  books: m.savings_movement_books,
  canteen: m.savings_movement_canteen,
  opening: m.savings_movement_opening,
};
const statuses = {
  credit: m.savings_movement_credit,
  debit: m.savings_movement_debit,
  pending: m.savings_movement_pending,
  carried: m.savings_movement_carried,
};

export function movementLabels(item: AccountMovement) {
  const day = accountDate(item.day);
  return {
    title: titles[item.title](),
    date: item.at === "—" ? day : day + " " + item.at,
    status: statuses[item.status](),
  };
}

export function printPassbooks(
  accounts: AccountRecord[],
  history: (account: AccountRecord) => readonly AccountMovement[],
) {
  printTable(m.savings_accounts_sheet_title(), {
    header: [
      m.savings_accounts_col_student(),
      m.savings_accounts_col_balance(),
      m.savings_accounts_history_desc(),
      m.savings_accounts_history_date(),
      m.savings_accounts_history_amount(),
      m.savings_accounts_history_status(),
    ],
    rows: accounts.flatMap((account) =>
      history(account).map((item) => {
        const labels = movementLabels(item);
        return [
          account.name + " (" + account.nis + ")",
          formatRupiah(account.balance),
          labels.title,
          labels.date,
          formatSignedRupiah(item.amount),
          labels.status,
        ];
      }),
    ),
  });
}

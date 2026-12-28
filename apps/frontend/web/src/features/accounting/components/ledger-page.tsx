import type { AccountLedger, BookAccount } from "@cendekia/api-client/accounting";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { FigureStrip } from "@cendekia/ui/components/figure-strip";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { useQuery } from "@tanstack/react-query";
import type { ReactNode } from "react";

import { errorMessage } from "~/api/errors";
import { ExportMenu } from "~/components/data-transfer/export-menu";
import { ListState } from "~/components/directory/directory-card";
import { BackTitle } from "~/components/page/back-title";

import { booksApi, keys } from "../hooks/books-api";
import { ledgerTable, rowText, shortDay } from "../model/ledger";
import { monthDays } from "../model/months";
import { plain } from "../model/words";
import type { OpenBooks } from "./with-books";

/** One account in a month: what it held, every change, and what it holds after each. */
export function LedgerPage({
  unit,
  account,
  month,
  books,
  switcher,
  onEdit,
  onBack,
}: {
  unit: string;
  account: string;
  month: string;
  books: OpenBooks;
  switcher: ReactNode;
  onEdit?: (account: BookAccount) => void;
  onBack: () => void;
}) {
  const query = useQuery({
    queryKey: keys.ledger(unit, account, month),
    queryFn: () => booksApi.ledger(unit, account, monthDays(month)),
  });
  const one = books.accounts.find(({ id }) => id === account);
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={
          <BackTitle back={m.acc_back()} onBack={onBack}>
            {one?.name ?? m.acc_account()}
          </BackTitle>
        }
        actions={
          <>
            {!!query.data?.rows.length && (
              <ExportMenu
                subject={m.acc_export_ledger({ name: query.data.account.name })}
                table={() => ledgerTable(query.data)}
              />
            )}
            {onEdit && one && <Button onClick={() => onEdit(one)}>{m.acc_account_edit()}</Button>}
            {switcher}
          </>
        }
      />
      {query.data && (
        <Block>
          <FigureStrip
            items={[
              { label: m.acc_balance_start(), value: formatRupiah(query.data.start) },
              { label: m.acc_balance_end(), value: formatRupiah(query.data.end) },
            ]}
          />
        </Block>
      )}
      <Block>
        <Card>
          <ListState query={query} explain={errorMessage}>
            {(ledger) => <LedgerRows rows={ledger.rows} />}
          </ListState>
        </Card>
      </Block>
    </Page>
  );
}

/** A table on a desk; on a phone each change shows its amount with the balance under it. */
function LedgerRows({ rows }: { rows: AccountLedger["rows"] }) {
  if (!rows.length)
    return (
      <p className="px-5 py-10 text-center text-sm text-muted-foreground">{m.acc_ledger_empty()}</p>
    );
  return (
    <DataList
      columns={[
        { label: m.acc_memo(), main: true },
        { label: m.acc_day(), width: "w-20", hide: "@xl" },
        { label: m.acc_debit(), width: "w-28", align: "right", hide: "@xl" },
        { label: m.acc_credit(), width: "w-28", align: "right", hide: "@xl" },
        { label: m.acc_balance(), width: "w-32", align: "right", strong: true },
      ]}
      rows={rows.map((row, index) => ({
        key: `${index}`,
        cells: [
          <span key="what" className="flex min-w-0 flex-col items-start gap-0.5">
            {rowText(row)}
            <span className="font-normal text-muted-foreground">
              <span className="@xl:hidden">{shortDay(row.day)} · </span>
              {row.number || m.acc_from_finance()}
            </span>
          </span>,
          shortDay(row.day),
          row.amount > 0 ? plain(row.amount) : "",
          row.amount < 0 ? plain(-row.amount) : "",
          <span key="balance" className="flex flex-col items-end">
            {plain(row.balance)}
            <span className="text-xs font-normal text-muted-foreground @xl:hidden">
              {row.amount > 0
                ? m.acc_debit_of({ amount: plain(row.amount) })
                : m.acc_credit_of({ amount: plain(-row.amount) })}
            </span>
          </span>,
        ],
      }))}
    />
  );
}

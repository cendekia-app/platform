import type { FinanceJournalEntry } from "@cendekia/api-client/accounting";
import { formatDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Card } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";

import { booksApi, keys } from "../hooks/books-api";
import { route, sides } from "../model/entry";
import { shortDay } from "../model/ledger";
import { monthDays } from "../model/months";
import { sourceLabel } from "../model/words";
import { EntryLines } from "./entry-lines";
import type { OpenBooks } from "./with-books";

/** What finance posted in a month, one row a day and kind. It is read from finance, so nobody types it twice. */
export function FinanceView({
  unit,
  month,
  books,
}: {
  unit: string;
  month: string;
  books: OpenBooks;
}) {
  const query = useQuery({
    queryKey: keys.finance(unit, month),
    queryFn: () => booksApi.finance(unit, monthDays(month)),
  });
  const [open, show] = useState<FinanceJournalEntry>();
  const nameOf = (id: string) => books.accounts.find((one) => one.id === id)?.name ?? "–";
  return (
    <Card>
      <ListState
        query={query}
        explain={errorMessage}
        empty={
          query.data?.length === 0 ? (
            <EmptyState title={m.acc_finance_empty()} description={m.acc_finance_empty_hint()} />
          ) : undefined
        }
      >
        {(items) => (
          <DataList
            columns={[
              { label: m.acc_finance_what(), main: true },
              { label: m.acc_day(), width: "w-24", hide: "@xl" },
              { label: m.acc_amount(), width: "w-32", align: "right", strong: true },
            ]}
            rows={items.toReversed().map((entry) => ({
              key: `${entry.day}${entry.source}`,
              onClick: () => show(entry),
              cells: [
                <span key="what" className="flex min-w-0 flex-col items-start gap-0.5">
                  {sourceLabel(entry.source)}
                  <span className="font-normal text-muted-foreground">
                    {route(entry.lines, nameOf)}
                  </span>
                  <span className="font-normal text-muted-foreground @xl:hidden">
                    {shortDay(entry.day)}
                  </span>
                </span>,
                shortDay(entry.day),
                formatRupiah(sides(entry.lines).debit),
              ],
            }))}
          />
        )}
      </ListState>
      {open && (
        <Sheet open onOpenChange={(visible) => !visible && show(undefined)}>
          <SheetContent>
            <SheetHeader>
              <SheetTitle>{sourceLabel(open.source)}</SheetTitle>
              <SheetDescription>
                {m.acc_finance_day({ day: formatDate(new Date(open.day)) })}
              </SheetDescription>
            </SheetHeader>
            <SheetBody>
              <EntryLines lines={open.lines} books={books} />
            </SheetBody>
          </SheetContent>
        </Sheet>
      )}
    </Card>
  );
}

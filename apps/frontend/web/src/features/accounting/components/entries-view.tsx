import type { BookEntry } from "@cendekia/api-client/accounting";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { DataList } from "@cendekia/ui/components/data-list";
import { useQuery } from "@tanstack/react-query";

import { allPages } from "~/api/all-pages";
import { errorMessage } from "~/api/errors";
import { ExportMenu } from "~/components/data-transfer/export-menu";
import { DirectoryCard } from "~/components/directory/directory-card";
import { usePrivateList } from "~/components/directory/use-private-list";

import { booksApi, keys } from "../hooks/books-api";
import { route, sides } from "../model/entry";
import { entryTable, shortDay } from "../model/ledger";
import { monthDays, monthOf } from "../model/months";
import { EntryState } from "./entry-reader";
import type { OpenBooks } from "./with-books";

/** What the school typed itself in a month, the latest first. */
export function EntriesView({
  unit,
  month,
  books,
  canRecord,
  onOpen,
  onOpening,
}: {
  unit: string;
  month: string;
  books: OpenBooks;
  canRecord: boolean;
  onOpen: (entry: BookEntry) => void;
  onOpening: () => void;
}) {
  const list = usePrivateList();
  const period = monthDays(month);
  const query = useQuery({
    queryKey: [...keys.entries(unit, month), list.token],
    queryFn: () => booksApi.entries(unit, period, list.term, list.cursor),
    gcTime: 0,
  });
  const nameOf = (id: string) => books.accounts.find((one) => one.id === id)?.name ?? "–";
  // The opening balance belongs to the first month, and is offered there until it is recorded.
  const opens =
    canRecord && month === monthOf(books.calendar.since) && !list.term && !list.previous;
  const recorded = query.data?.items.some(({ opening, reversedBy }) => opening && !reversedBy);
  return (
    <DirectoryCard<BookEntry>
      list={list}
      query={query}
      explain={errorMessage}
      placeholder={m.acc_search()}
      filters={
        <>
          {opens && query.data && !recorded && (
            <Button onClick={onOpening}>{m.acc_opening_add()}</Button>
          )}
          {!!query.data?.items.length && (
            <ExportMenu
              subject={m.acc_export_entries()}
              table={async () =>
                entryTable(
                  await allPages((next) => booksApi.entries(unit, period, list.term, next)),
                  books,
                )
              }
            />
          )}
        </>
      }
      empty={
        list.term
          ? { title: m.ofc_no_match() }
          : { title: m.acc_entries_empty(), description: m.acc_entries_empty_hint() }
      }
    >
      {(items) => (
        <DataList
          columns={[
            { label: m.acc_memo(), main: true },
            { label: m.acc_day(), width: "w-24", hide: "@xl" },
            { label: m.acc_number(), width: "w-32", hide: "@3xl" },
            { label: m.acc_amount(), width: "w-32", align: "right", strong: true },
          ]}
          rows={items.map((entry) => ({
            key: entry.id,
            onClick: () => onOpen(entry),
            cells: [
              <span key="memo" className="flex min-w-0 flex-col items-start gap-0.5">
                <span className="line-clamp-2">{entry.memo}</span>
                <span className="font-normal text-muted-foreground">
                  {route(entry.lines, nameOf)}
                </span>
                <span className="font-normal text-muted-foreground @xl:hidden">
                  {shortDay(entry.day)}
                </span>
                <EntryState entry={entry} />
              </span>,
              shortDay(entry.day),
              entry.number,
              formatRupiah(sides(entry.lines).debit),
            ],
          }))}
        />
      )}
    </DirectoryCard>
  );
}

import type { LibraryLoan } from "@cendekia/api-client/library";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Card } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block } from "@cendekia/ui/components/page";
import { Select } from "@cendekia/ui/components/select";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { allPages } from "~/api/all-pages";
import { errorMessage } from "~/api/errors";
import { ExportMenu } from "~/components/data-transfer/export-menu";
import { ListState, Pager } from "~/components/directory/directory-card";
import { usePages } from "~/hooks/use-pages";

import { keys, libraryApi, type LoanFilter } from "../hooks/library-api";
import { usePeople } from "../hooks/use-people";
import { groupOf, lateText, loanTable, nameOf } from "../model/loan";

type When = "all" | "late";
const everybody = "all";
const staffOnly = "staff";

/** The books that are out, first due first, by class and by late only. */
export function LoansList({ unit, onOpen }: { unit: string; onOpen: (loan: LibraryLoan) => void }) {
  const [when, setWhen] = useState<When>("all");
  const [who, setWho] = useState(everybody);
  const pages = usePages();
  const { classes } = usePeople(unit);
  const filter: LoanFilter = {
    ...(when === "late" && { late: true }),
    ...(who === staffOnly ? { staff: true } : who !== everybody && { classId: who }),
  };
  const query = useQuery({
    queryKey: [...keys.loans(unit), when, who, pages.cursor],
    queryFn: () => libraryApi.loans(unit, filter, pages.cursor),
    // What a child reads leaves memory with the screen.
    gcTime: 0,
  });
  const { data } = query;
  const narrowed = when === "late" || who !== everybody;
  return (
    <Block>
      <Card>
        <Toolbar<When>
          inset
          status={{
            label: m.lib_out(),
            value: when,
            onChange: (next) => {
              pages.first();
              setWhen(next);
            },
            options: [
              { value: "all", label: m.lib_all(), count: data?.out },
              { value: "late", label: m.lib_late(), count: data?.late },
            ],
          }}
          filters={
            <>
              <Select
                aria-label={m.lib_borrower()}
                className="w-48"
                value={who}
                onValueChange={(next) => {
                  pages.first();
                  setWho(next);
                }}
                options={[
                  { value: everybody, label: m.lib_everybody() },
                  ...classes.map(({ id, name }) => ({ value: id, label: name })),
                  { value: staffOnly, label: m.lib_staff() },
                ]}
              />
              {!!data?.items.length && (
                <ExportMenu
                  subject={when === "late" ? m.lib_late_subject() : m.lib_out_subject()}
                  table={async () =>
                    loanTable(await allPages((next) => libraryApi.loans(unit, filter, next)))
                  }
                />
              )}
            </>
          }
        />
        <ListState
          query={query}
          explain={errorMessage}
          empty={
            data?.items.length === 0 ? (
              <EmptyState title={narrowed ? m.lib_none_like_this() : m.lib_none_out()} />
            ) : undefined
          }
        >
          {({ items }) => <Loans {...{ items, onOpen }} />}
        </ListState>
        <Pager {...pages.pager(data?.nextCursor)} />
      </Card>
    </Block>
  );
}

function Loans({
  items,
  onOpen,
}: {
  items: readonly LibraryLoan[];
  onOpen: (loan: LibraryLoan) => void;
}) {
  return (
    <DataList
      columns={[
        { label: m.lib_book(), main: true },
        { label: m.lib_borrower(), width: "w-52", hide: "@2xl" },
        { label: m.aff_class(), width: "w-28", hide: "@2xl" },
        { label: m.lib_due_on(), width: "w-36", strong: true },
      ]}
      rows={items.map((loan) => ({
        key: loan.id,
        onClick: () => onOpen(loan),
        cells: [
          <span key="book" className="flex min-w-0 flex-col">
            <span className="line-clamp-2">{loan.title}</span>
            <span className="font-normal text-muted-foreground @2xl:hidden">
              {`${nameOf(loan.reader)}, ${groupOf(loan.reader)}`}
            </span>
          </span>,
          nameOf(loan.reader),
          groupOf(loan.reader),
          loan.lateDays > 0 ? (
            <Badge key="late" tone="danger">
              {lateText(loan.lateDays)}
            </Badge>
          ) : (
            formatDate(loan.dueOn)
          ),
        ],
      }))}
    />
  );
}

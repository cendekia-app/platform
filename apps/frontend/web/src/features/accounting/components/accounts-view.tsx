import type { BookAccount } from "@cendekia/api-client/accounting";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { PlusIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";

import { booksApi, keys } from "../hooks/books-api";
import { monthDays } from "../model/months";
import { kindLabel } from "../model/words";
import type { JournalStep } from "./journal-dialogs";
import type { OpenBooks } from "./with-books";

const kinds = Object.keys(kindLabel) as BookAccount["kind"][];

/** Every account with its balance at the end of a month, and the funds beside them. A row opens the ledger. */
export function AccountsView({
  unit,
  month,
  books,
  canChange,
  onOpen,
  onAsk,
}: {
  unit: string;
  month: string;
  books: OpenBooks;
  canChange: boolean;
  onOpen: (id: string) => void;
  onAsk: (step: JournalStep) => void;
}) {
  const period = monthDays(month);
  const query = useQuery({
    queryKey: keys.statements(unit, period),
    queryFn: () => booksApi.statements(unit, period),
  });
  return (
    <div className="grid items-start gap-3 @4xl:grid-cols-[minmax(0,1fr)_22rem]">
      <Card>
        <CardHeader
          title={m.acc_view_accounts()}
          actions={
            canChange && (
              <Button onClick={() => onAsk({ kind: "account" })}>
                <PlusIcon aria-hidden />
                {m.acc_account_add()}
              </Button>
            )
          }
        />
        <ListState query={query} explain={errorMessage}>
          {({ current }) => {
            const ends = new Map(current.accounts.map(({ accountId, end }) => [accountId, end]));
            return kinds.map((kind) => (
              <section
                key={kind}
                aria-label={kindLabel[kind]()}
                className="border-t first:border-0"
              >
                <h4 className="px-4 pt-4 text-sm font-semibold">{kindLabel[kind]()}</h4>
                <DataList
                  header={false}
                  columns={[
                    { label: m.acc_account(), main: true },
                    { label: m.acc_code(), width: "w-16", hide: "@xl" },
                    { label: m.acc_balance(), width: "w-36", align: "right", strong: true },
                  ]}
                  rows={books.accounts
                    .filter((one) => one.kind === kind && (!one.archived || ends.get(one.id)))
                    .map((one) => ({
                      key: one.id,
                      onClick: () => onOpen(one.id),
                      cells: [
                        <span key="name" className="flex flex-wrap items-center gap-x-2 gap-y-1">
                          {one.name}
                          {one.archived && <Badge>{m.acc_archived()}</Badge>}
                        </span>,
                        one.code,
                        formatRupiah(ends.get(one.id) ?? 0),
                      ],
                    }))}
                />
              </section>
            ));
          }}
        </ListState>
      </Card>
      <Card>
        <CardHeader
          title={m.acc_funds()}
          actions={
            canChange && (
              <Button aria-label={m.acc_fund_add()} onClick={() => onAsk({ kind: "fund" })}>
                <PlusIcon aria-hidden />
                {m.acc_add()}
              </Button>
            )
          }
        />
        <DataList
          header={false}
          columns={[
            { label: m.acc_fund(), main: true },
            { label: m.acc_fund_use(), width: "w-28", align: "right" },
          ]}
          rows={books.funds.map((one) => ({
            key: one.id,
            onClick: canChange ? () => onAsk({ kind: "fund", one }) : undefined,
            cells: [
              <span key="name" className="flex flex-wrap items-center gap-2">
                {one.name}
                {one.archived && <Badge>{m.acc_archived()}</Badge>}
              </span>,
              one.restricted ? m.acc_restricted_short() : m.acc_free_short(),
            ],
          }))}
        />
      </Card>
    </div>
  );
}

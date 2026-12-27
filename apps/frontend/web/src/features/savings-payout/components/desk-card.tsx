import type { DuePayout, DuePayoutPage, Payout, PayoutBatch } from "@cendekia/api-client/finance";
import { formatDateTime, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardFooter } from "@cendekia/ui/components/card";
import { DataList, NameCell, type DataColumn } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Select } from "@cendekia/ui/components/select";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { HandCoinsIcon } from "@phosphor-icons/react";
import {
  keepPreviousData,
  useInfiniteQuery,
  useQuery,
  type InfiniteData,
  type UseInfiniteQueryResult,
} from "@tanstack/react-query";
import { useDeferredValue, useState } from "react";

import { errorMessage } from "~/api/errors";
import { Money } from "~/components/dashboard/money";
import { ListState } from "~/components/directory/directory-card";
import { asTimeZone, unitZoneQuery } from "~/lib/pin-lock";

import { payoutApi } from "../hooks/payout-api";
import { blocks, reasons } from "../model/payout";
import { PaidSheet } from "./paid-sheet";
import { PaySheet } from "./pay-sheet";

type View = "due" | "paid";
const everyone = "all";
const leavers = "left";

/** The desk: who may be paid today, and who was. */
export function DeskCard({
  unit,
  batches,
  mayPay,
  className,
}: {
  unit: string;
  batches: PayoutBatch[];
  mayPay: boolean;
  className?: string;
}) {
  const [view, setView] = useState<View>("due");
  const [search, setSearch] = useState("");
  const [group, setGroup] = useState(everyone);
  const [opened, open] = useState<DuePayout>();
  const q = useDeferredValue(search.trim());
  const due = useInfiniteQuery({
    queryKey: ["cash", unit, "payouts", "due", q, group],
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam }) =>
      payoutApi.due(unit, {
        ...(q ? { q } : {}),
        ...(group === leavers ? { left: true } : {}),
        ...(group !== leavers && group !== everyone ? { classGroupId: group } : {}),
        ...(pageParam ? { cursor: pageParam } : {}),
      }),
    getNextPageParam: (page) => page.nextCursor,
    placeholderData: keepPreviousData,
  });
  // The list drops a line once it is paid; the sheet keeps the last one it saw to show the result.
  const current =
    opened &&
    (due.data?.pages.flatMap((page) => page.items).find((row) => lineOf(row) === lineOf(opened)) ??
      opened);
  const classes = new Map(
    batches
      .filter((batch) => batch.status === "open")
      .flatMap((batch) =>
        batch.classes.map((row) => [row.classGroupId, row.className ?? "-"] as const),
      ),
  );
  return (
    <Card className={className}>
      <div className="border-b">
        <Toolbar
          inset
          status={{
            value: view,
            onChange: setView,
            label: m.payout_view(),
            options: [
              { value: "due", label: m.payout_view_due() },
              { value: "paid", label: m.payout_view_paid() },
            ],
          }}
          {...(view === "due"
            ? {
                search,
                onSearch: (text: string) => setSearch(text.slice(0, 100)),
                placeholder: m.payout_search(),
                filters: (
                  <Select
                    aria-label={m.payout_filter()}
                    value={group}
                    onValueChange={setGroup}
                    options={[
                      { value: everyone, label: m.payout_filter_all() },
                      { value: leavers, label: m.payout_filter_left() },
                      ...Array.from(classes, ([value, label]) => ({ value, label })),
                    ]}
                  />
                ),
              }
            : {})}
        />
      </div>
      {view === "paid" ? (
        <Paid unit={unit} />
      ) : (
        <DueList query={due} filtered={q !== "" || group !== everyone} onOpen={open} />
      )}
      {current && (
        <PaySheet
          key={lineOf(current)}
          unit={unit}
          due={current}
          mayPay={mayPay}
          onClose={() => {
            open(undefined);
            queueMicrotask(() =>
              document
                .querySelector<HTMLElement>(`[data-focus-key="payout-${lineOf(current)}"]`)
                ?.focus(),
            );
          }}
        />
      )}
    </Card>
  );
}

function DueList({
  query,
  filtered,
  onOpen,
}: {
  query: UseInfiniteQueryResult<InfiniteData<DuePayoutPage>>;
  filtered: boolean;
  onOpen: (row: DuePayout) => void;
}) {
  const first = query.data?.pages[0];
  return (
    <>
      <ListState
        query={query}
        explain={errorMessage}
        empty={
          first?.items.length === 0 ? (
            <EmptyState
              icon={<HandCoinsIcon />}
              title={filtered ? m.payout_due_none() : m.payout_due_empty()}
              description={filtered ? undefined : m.payout_due_empty_hint()}
            />
          ) : undefined
        }
      >
        {({ pages }) => <Due rows={pages.flatMap((page) => page.items)} onOpen={onOpen} />}
      </ListState>
      {query.hasNextPage && <More query={query} />}
      {first && first.totalCount > 0 && (
        <CardFooter className="justify-between">
          <span>{m.payout_due_count({ count: formatNumber(first.totalCount) })}</span>
          <span className="text-foreground">
            <Money value={first.totalAmount} />
          </span>
        </CardFooter>
      )}
    </>
  );
}

function More({
  query,
}: {
  query: { isFetchingNextPage: boolean; fetchNextPage: () => Promise<unknown> };
}) {
  return (
    <div className="flex justify-center p-3">
      <Button loading={query.isFetchingNextPage} onClick={() => void query.fetchNextPage()}>
        {m.withdrawal_more()}
      </Button>
    </div>
  );
}

const dueColumns: DataColumn[] = [
  { label: m.withdrawal_col_student(), main: true },
  { label: m.payout_col_reason(), width: "w-44", hide: "@xl" },
  { label: m.withdrawal_col_amount(), width: "w-28", align: "right", strong: true },
];

function Due({ rows, onOpen }: { rows: DuePayout[]; onOpen: (row: DuePayout) => void }) {
  return (
    <DataList
      columns={dueColumns}
      rows={rows.map((row) => ({
        key: lineOf(row),
        focusKey: `payout-${lineOf(row)}`,
        onClick: () => onOpen(row),
        ...(row.blocked ? { tone: "warning" as const } : {}),
        cells: [
          <NameCell
            key="name"
            name={row.studentName ?? "-"}
            tags={[
              ...(row.className ? [row.className] : []),
              ...(row.blocked ? [blocks[row.blocked].short()] : []),
            ]}
          />,
          reasons[row.reason](),
          <Money key="amount" value={row.amount} />,
        ],
      }))}
    />
  );
}

const lineOf = (row: DuePayout) => `${row.accountId}-${row.batchId ?? leavers}`;

const paidColumns: DataColumn[] = [
  { label: m.withdrawal_col_student(), main: true },
  { label: m.payout_col_receipt(), width: "w-36", hide: "@xl" },
  { label: m.payout_col_paid_at(), width: "w-40", hide: "@2xl" },
  { label: m.withdrawal_col_amount(), width: "w-28", align: "right", strong: true },
];

function Paid({ unit }: { unit: string }) {
  const [opened, open] = useState<Payout>();
  const timeZone = asTimeZone(useQuery(unitZoneQuery(unit)).data);
  const paid = useInfiniteQuery({
    queryKey: ["cash", unit, "payouts", "paid"],
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam }) => payoutApi.paid(unit, pageParam),
    getNextPageParam: (page) => page.nextCursor,
  });
  return (
    <>
      <ListState
        query={paid}
        explain={errorMessage}
        empty={
          paid.data?.pages[0]?.items.length === 0 ? (
            <EmptyState title={m.payout_paid_empty()} />
          ) : undefined
        }
      >
        {({ pages }) => (
          <DataList
            columns={paidColumns}
            rows={pages
              .flatMap((page) => page.items)
              .map((row) => ({
                key: row.id,
                onClick: () => open(row),
                cells: [
                  <NameCell
                    key="name"
                    name={row.studentName ?? "-"}
                    tags={row.className ? [row.className] : []}
                  />,
                  row.receiptNumber,
                  formatDateTime(new Date(row.paidAt), { timeZone }),
                  <Money key="amount" value={row.amount} />,
                ],
              }))}
          />
        )}
      </ListState>
      {paid.hasNextPage && <More query={paid} />}
      {opened && (
        <PaidSheet
          unit={unit}
          payout={opened}
          timeZone={timeZone}
          onClose={() => open(undefined)}
        />
      )}
    </>
  );
}

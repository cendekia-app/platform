import { formatCalendarDay, formatDateTime, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { ErrorState } from "@cendekia/ui/components/error-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Skeleton, SkeletonGroup } from "@cendekia/ui/components/skeleton";
import { Tag } from "@cendekia/ui/components/tag";
import { useInfiniteQuery, useQuery, type UseInfiniteQueryResult } from "@tanstack/react-query";
import { useState, type ReactNode } from "react";

import { Money } from "~/components/dashboard/money";
import { asTimeZone, unitZoneQuery } from "~/lib/pin-lock";

import type { Correction, DepositEntry, DepositHistoryRepository } from "../model/deposit-history";
import { CorrectionSheet } from "./correction-sheet";
import { channelText, correctionMeta } from "./correction-status";
import { DepositSheet } from "./deposit-sheet";

type Props = {
  unit: string;
  /** The class picked in the header; null shows every class the person may read. */
  group: string | null;
  repository: DepositHistoryRepository;
  canCorrect: boolean;
  canReadCorrections: boolean;
};

/** Deposits already recorded, and the way to put a wrong one right (spec 0001 FR-018, FR-021). */
export function DepositHistoryPage(props: Props) {
  const { unit, group, repository, canReadCorrections } = props;
  const [view, setView] = useState<"deposits" | "corrections">("deposits");
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.cs_history()} />
      <Block>
        <Card>
          {canReadCorrections && (
            <div className="border-b p-4">
              <Segmented
                label={m.cs_history()}
                value={view}
                onChange={setView}
                options={[
                  { value: "deposits", label: m.correction_tab_deposits() },
                  { value: "corrections", label: m.correction_tab_corrections() },
                ]}
              />
            </div>
          )}
          {view === "deposits" ? (
            <Deposits
              unit={unit}
              group={group}
              repository={repository}
              canCorrect={props.canCorrect}
            />
          ) : (
            <Corrections unit={unit} repository={repository} canCancel={props.canCorrect} />
          )}
        </Card>
      </Block>
    </Page>
  );
}

type Paged<T> = UseInfiniteQueryResult<{ pages: { items: T[]; nextCursor?: string }[] }>;

/** The list with its loading, failed and empty states, and the way to older rows. */
function Rows<T extends { id: string }>({
  query,
  empty,
  next,
  row,
}: {
  query: Paged<T>;
  empty: string;
  next: string;
  row: (item: T) => ReactNode;
}) {
  if (query.isPending) {
    return (
      <SkeletonGroup className="flex flex-col gap-3 p-4">
        <Skeleton className="h-14" />
        <Skeleton className="h-14" />
        <Skeleton className="h-14" />
      </SkeletonGroup>
    );
  }
  if (query.isError && !query.data) return <ErrorState onRetry={() => void query.refetch()} />;
  const items = query.data.pages.flatMap((page) => page.items);
  if (!items.length) return <EmptyState title={empty} description={next} />;
  return (
    <>
      <ul className="divide-y">
        {items.map((item) => (
          <li key={item.id}>{row(item)}</li>
        ))}
      </ul>
      {query.hasNextPage && (
        <div className="mt-auto border-t p-4">
          <Button
            loading={query.isFetchingNextPage}
            onClick={() => void query.fetchNextPage()}
            className="pointer-coarse:min-h-11"
          >
            {m.deposit_more()}
          </Button>
        </div>
      )}
    </>
  );
}

function RowButton({ onClick, children }: { onClick: () => void; children: ReactNode }) {
  return (
    <button
      type="button"
      onClick={onClick}
      className="flex w-full items-center gap-3 px-4 py-3.5 text-left text-sm transition-colors outline-none hover:bg-subtle focus-visible:shadow-focus sm:px-5"
    >
      {children}
    </button>
  );
}

function Deposits({
  unit,
  group,
  repository,
  canCorrect,
}: Pick<Props, "unit" | "group" | "repository" | "canCorrect">) {
  const [open, setOpen] = useState<DepositEntry | null>(null);
  const query = useInfiniteQuery({
    queryKey: ["cash", unit, "deposit-history", group],
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam }) => repository.deposits(unit, group, pageParam),
    getNextPageParam: (page) => page.nextCursor,
  });
  return (
    <>
      <Rows<DepositEntry>
        query={query}
        empty={m.correction_no_deposits()}
        next={m.correction_no_deposits_next()}
        row={(item) => (
          <RowButton onClick={() => setOpen(item)}>
            <span className="min-w-0 flex-1">
              <span className="block font-medium">
                {item.day ? formatCalendarDay(item.day) : "-"}
              </span>
              <span className="mt-1 flex flex-wrap gap-1">
                {item.className && <Tag>{m.cs_class({ group: item.className })}</Tag>}
                {item.channel && <Tag>{channelText(item.channel)}</Tag>}
                <Tag>{m.cs_savers({ count: item.savers })}</Tag>
                {item.corrected > 0 && (
                  <Badge tone="info">{m.correction_count({ count: item.corrected })}</Badge>
                )}
              </span>
            </span>
            <span className="flex shrink-0 flex-col items-end gap-1">
              {item.corrected > 0 && (
                <span className="text-xs text-muted-foreground tabular line-through">
                  <span className="sr-only">{m.approval_before()} </span>
                  {formatRupiah(item.total)}
                </span>
              )}
              <span className="font-semibold tabular">
                <Money value={item.standing} />
              </span>
            </span>
          </RowButton>
        )}
      />
      {open && (
        <DepositSheet
          unit={unit}
          deposit={open}
          repository={repository}
          canCorrect={canCorrect}
          onClose={() => setOpen(null)}
        />
      )}
    </>
  );
}

function Corrections({
  unit,
  repository,
  canCancel,
}: Pick<Props, "unit" | "repository"> & { canCancel: boolean }) {
  const [open, setOpen] = useState<Correction | null>(null);
  const zone = useQuery(unitZoneQuery(unit));
  const timeZone = asTimeZone(zone.data);
  const query = useInfiniteQuery({
    queryKey: ["cash", unit, "corrections"],
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam }) => repository.corrections(unit, pageParam),
    getNextPageParam: (page) => page.nextCursor,
  });
  return (
    <>
      <Rows<Correction>
        query={query}
        empty={m.correction_none()}
        next={m.correction_none_next()}
        row={(item) => {
          const meta = correctionMeta[item.status];
          const name = item.student ?? m.approval_correction_untitled();
          return (
            <RowButton onClick={() => setOpen(item)}>
              <span className="min-w-0 flex-1">
                <span className="block font-medium">{name}</span>
                <span className="mt-1 flex flex-wrap gap-1">
                  {item.className && <Tag>{item.className}</Tag>}
                  <Tag>{formatDateTime(new Date(item.requestedAt), { timeZone })}</Tag>
                </span>
              </span>
              <span className="flex shrink-0 flex-col items-end gap-1">
                <span className="text-xs text-muted-foreground tabular line-through">
                  <span className="sr-only">{m.approval_before()} </span>
                  {formatRupiah(item.before)}
                </span>
                <span className="font-semibold tabular">
                  {item.after === null ? m.approval_cancel_deposit() : formatRupiah(item.after)}
                </span>
                <Badge tone={meta.tone}>{meta.label()}</Badge>
              </span>
            </RowButton>
          );
        }}
      />
      {open && (
        <CorrectionSheet
          unit={unit}
          correction={open}
          repository={repository}
          canCancel={canCancel}
          timeZone={timeZone}
          onChanged={setOpen}
          onClose={() => setOpen(null)}
        />
      )}
    </>
  );
}

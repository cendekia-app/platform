import { formatDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { ErrorState } from "@cendekia/ui/components/error-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Skeleton, SkeletonGroup } from "@cendekia/ui/components/skeleton";
import { Tag } from "@cendekia/ui/components/tag";
import { cn } from "@cendekia/ui/lib/utils";
import { CheckCircleIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useEffect, useRef, useState, type ReactNode } from "react";

import { PageMessage } from "~/components/states/page-message";
import { asTimeZone, unitZoneQuery } from "~/lib/pin-lock";
import { useRepositories } from "~/providers/repositories";

import { itemKey, type ApprovalItem, type ApprovalKind } from "../model/approval-repository";
import { itemAmount, itemTitle, kindMeta } from "./approval-text";
import { DecisionCard } from "./decision-card";
import { PolicyNotice } from "./policy-notice";

const allClear = <CheckCircleIcon aria-hidden />;

/**
 * What waits for this person's decision (spec 0013 FR-003, FR-022; corrections 0001 FR-019): the queue on the left,
 * one decision on the right. A phone shows one at a time.
 */
export function ApprovalsPage({
  unit,
  kinds,
  canDecidePolicies,
  elsewhere,
}: {
  unit: string | null;
  kinds: readonly ApprovalKind[];
  canDecidePolicies: boolean;
  /** What waits on the pages of other features. */
  elsewhere?: ReactNode;
}) {
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.nav_approvals()} />
      {unit && canDecidePolicies && <PolicyNotice unit={unit} />}
      {unit && elsewhere}
      {unit && kinds.length > 0 && <Inbox unit={unit} kinds={kinds} />}
      {unit && !kinds.length && (
        <Block>
          <PageMessage icon={allClear} description={m.approval_empty_next()}>
            {m.approvals_queue_empty()}
          </PageMessage>
        </Block>
      )}
      {!unit && (
        <Block>
          <PageMessage>{m.approval_pick_unit()}</PageMessage>
        </Block>
      )}
    </Page>
  );
}

function Inbox({ unit, kinds }: { unit: string; kinds: readonly ApprovalKind[] }) {
  const { approvals } = useRepositories();
  const queue = useQuery({
    queryKey: ["cash", unit, "approvals", ...kinds],
    queryFn: () => approvals.pending(unit, kinds),
  });
  // The picked item itself, not its key: a decided one must stay on screen after the list drops it.
  const [picked, setPicked] = useState<ApprovalItem | null>(null);
  const [busy, setBusy] = useState(false);
  const back = useRef<string | null>(null);

  useEffect(() => {
    if (picked || !back.current) return;
    document.querySelector<HTMLElement>(`[data-focus-key="${back.current}"]`)?.focus();
    back.current = null;
  }, [picked]);

  if (queue.isPending) {
    return (
      <SkeletonGroup>
        <Skeleton className="h-16" />
        <Skeleton className="h-16" />
        <Skeleton className="h-16" />
      </SkeletonGroup>
    );
  }
  if (queue.isError && !queue.data) return <ErrorState onRetry={() => void queue.refetch()} />;

  const items = queue.data;
  if (!items.length && !picked) {
    return (
      <Block>
        <PageMessage icon={allClear} description={m.approval_empty_next()}>
          {m.approvals_queue_empty()}
        </PageMessage>
      </Block>
    );
  }
  // Wide screens open the longest wait at once; a phone keeps the queue until one is tapped.
  const current = picked ?? items[0]!;
  const next = items.find((item) => itemKey(item) !== itemKey(current));
  const close = () => {
    back.current = itemKey(current);
    setPicked(null);
  };
  return (
    <Block className="@container">
      <div className="grid items-start gap-3 @4xl:grid-cols-[22rem_minmax(0,1fr)]">
        <div className={cn("flex-col", picked ? "hidden @4xl:flex" : "flex")}>
          <Queue
            unit={unit}
            items={items}
            current={itemKey(current)}
            busy={busy}
            onPick={setPicked}
          />
        </div>
        <div className={cn("flex-col", picked ? "flex" : "hidden @4xl:flex")}>
          <DecisionCard
            key={itemKey(current)}
            unit={unit}
            item={current}
            onHold={(held) => {
              setBusy(held);
              // Keep what is being decided even if a refresh drops it from the queue.
              if (held) setPicked(current);
            }}
            onBack={close}
            onNext={next ? () => setPicked(next) : undefined}
          />
        </div>
      </div>
    </Block>
  );
}

function Queue({
  unit,
  items,
  current,
  busy,
  onPick,
}: {
  unit: string;
  items: ApprovalItem[];
  current: string;
  busy: boolean;
  onPick: (item: ApprovalItem) => void;
}) {
  const zone = useQuery(unitZoneQuery(unit));
  const timeZone = asTimeZone(zone.data);
  return (
    <Card>
      <CardHeader
        title={m.approvals_queue_title()}
        description={m.approvals_queue_waiting({ count: items.length })}
      />
      {items.length ? (
        <ul className="flex flex-col gap-0.5 p-2">
          {items.map((item) => {
            const meta = kindMeta[item.kind];
            const amount = itemAmount(item);
            const key = itemKey(item);
            return (
              <li key={key}>
                <button
                  type="button"
                  data-focus-key={key}
                  disabled={busy}
                  aria-current={key === current ? "true" : undefined}
                  onClick={() => onPick(item)}
                  className="flex w-full items-start gap-3 rounded-lg px-3 py-3 text-left outline-none hover:bg-muted focus-visible:shadow-focus @4xl:aria-[current]:bg-subtle"
                >
                  <meta.icon className="mt-0.5 size-5 shrink-0 text-muted-foreground" aria-hidden />
                  <span className="min-w-0 flex-1">
                    <span className="block text-sm font-medium">{itemTitle(item)}</span>
                    <span className="mt-1 flex flex-wrap gap-1">
                      <Tag>{meta.label()}</Tag>
                      <Tag>{formatDate(new Date(item.requestedAt), { timeZone })}</Tag>
                    </span>
                  </span>
                  {amount !== null && (
                    <span className="shrink-0 text-sm font-semibold tabular">
                      {formatRupiah(amount)}
                    </span>
                  )}
                </button>
              </li>
            );
          })}
        </ul>
      ) : (
        <EmptyState icon={allClear} title={m.approvals_queue_empty()} />
      )}
    </Card>
  );
}

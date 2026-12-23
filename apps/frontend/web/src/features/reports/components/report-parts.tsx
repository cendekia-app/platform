import type { MovementTotals } from "@cendekia/api-client/finance";
import { formatDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { ErrorState } from "@cendekia/ui/components/error-state";
import { Block } from "@cendekia/ui/components/page";
import { Skeleton, SkeletonGroup } from "@cendekia/ui/components/skeleton";
import { cn } from "@cendekia/ui/lib/utils";

import { Money } from "~/components/dashboard/money";

/** An amount the server left out is unknown, never zero. */
export function money(amount?: number | null) {
  return amount == null ? "—" : formatRupiah(amount);
}
export function day(date?: string | null) {
  return date ? formatDate(new Date(date)) : "—";
}

/** How the opening balance became the closing one, so the figures can be added up by hand. */
export function Movements({ totals }: { totals: MovementTotals }) {
  const parts = [
    [m.sr_opening(), totals.openingBalance],
    [m.sr_deposit(), totals.depositAmount],
    [m.sr_deduction(), -totals.deductionAmount],
    [m.sr_withdrawal(), -totals.withdrawalAmount],
    [m.sr_correction(), totals.correctionNetAmount],
    [m.sr_payout(), -(totals.payoutAmount ?? 0)],
  ] as const;
  return (
    <Block>
      <Card>
        <div className="flex flex-col gap-1.5 px-5 pt-5 pb-4">
          <span className="text-sm text-muted-foreground">{m.sr_closing()}</span>
          <Money value={totals.closingBalance} size="xl" />
        </div>
        <dl className="mx-2 mb-2 grid grid-cols-2 gap-px overflow-hidden rounded-xl bg-border text-sm @2xl:grid-cols-3 @5xl:grid-cols-6">
          {parts.map(([label, amount]) => (
            <div key={label} className="flex min-w-0 flex-col gap-0.5 bg-subtle px-3 py-2.5">
              <dt className="truncate text-xs text-muted-foreground">{label}</dt>
              <dd className={cn("font-semibold tabular", !amount && "text-muted-foreground")}>
                {formatRupiah(amount || 0)}
              </dd>
            </div>
          ))}
        </dl>
      </Card>
    </Block>
  );
}

type Loading = { isError: boolean; refetch: () => unknown };

/** The space a report takes while it loads, or the way to try again. */
export function Wait({ query }: { query: Loading }) {
  return (
    <Block>
      {query.isError ? (
        <ErrorState title={m.sr_error()} onRetry={() => void query.refetch()} />
      ) : (
        <SkeletonGroup label={m.sr_loading()} className="grid gap-3">
          <Skeleton className="h-40 rounded-xl" />
          <Skeleton className="h-64 rounded-xl" />
        </SkeletonGroup>
      )}
    </Block>
  );
}

export function More({
  query,
}: {
  query: { hasNextPage: boolean; isFetchingNextPage: boolean; fetchNextPage: () => unknown };
}) {
  if (!query.hasNextPage) return null;
  return (
    <div className="border-t p-3">
      <Button
        variant="ghost"
        className="w-full"
        loading={query.isFetchingNextPage}
        onClick={() => void query.fetchNextPage()}
      >
        {m.sr_more()}
      </Button>
    </div>
  );
}

export function CloseBadge({ status }: { status: string }) {
  if (status === "locked") return <Badge tone="success">{m.sr_locked()}</Badge>;
  return status === "awaiting_close" ? (
    <Badge tone="warning">{m.sr_waiting()}</Badge>
  ) : (
    <Badge>{m.sr_none()}</Badge>
  );
}
/** Who has to act: on a day that is still open, or on cash that did not match. Nobody when all is settled. */
export function nextActor(row: {
  closeStatus: string;
  physicalDifference?: number;
  responsibleRole: string;
}) {
  const role = row.responsibleRole === "principal" ? m.sr_principal() : m.sr_treasurer();
  if (row.closeStatus !== "locked") return m.sr_waits_for({ role });
  return row.physicalDifference ? m.sr_followed_by({ role }) : undefined;
}

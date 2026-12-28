import type { SavingsTaskKind } from "@cendekia/api-client/finance";
import { formatDate, formatDateTime, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { ErrorState } from "@cendekia/ui/components/error-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Skeleton, SkeletonGroup } from "@cendekia/ui/components/skeleton";
import { ArrowRightIcon } from "@phosphor-icons/react";
import { Link } from "@tanstack/react-router";
import { useEffect, useState } from "react";

import { NotFoundScreen } from "~/components/states/not-found-screen";

import { useTasks } from "../hooks/use-custody";

const labels: Record<SavingsTaskKind, () => string> = {
  handover_awaiting_count: m.cash_task_open,
  handover_disputed: m.cash_task_dispute,
  day_unclosed: m.cash_task_unclosed,
  shortage_open: m.cash_task_shortage,
  deduction_awaiting_guardian: m.cash_task_guardian,
  purpose_change_awaiting_approval: m.cash_task_change,
  purpose_payment_awaiting_approval: m.cash_task_payment,
  payout_awaiting_approval: m.cash_task_payout,
  leaver_savings: m.cash_task_leaver,
};

const routes: Partial<
  Record<
    SavingsTaskKind,
    | "/savings/handovers"
    | "/savings/closing"
    | "/savings/custody"
    | "/savings/deductions"
    | "/savings/payouts"
    | "/approvals"
  >
> = {
  handover_awaiting_count: "/savings/handovers",
  handover_disputed: "/savings/handovers",
  day_unclosed: "/savings/closing",
  shortage_open: "/savings/custody",
  deduction_awaiting_guardian: "/savings/deductions",
  purpose_change_awaiting_approval: "/approvals",
  purpose_payment_awaiting_approval: "/approvals",
  payout_awaiting_approval: "/savings/payouts",
  leaver_savings: "/savings/payouts",
};

export function SavingsTasks({
  unit,
  allowed,
  loading = false,
}: {
  unit: string | null;
  allowed: boolean;
  loading?: boolean;
}) {
  if (loading) {
    return (
      <Page>
        <PageHeader title={m.cash_tasks()} />
        <Block>
          <SkeletonGroup label={m.shell_nav_loading()} className="grid gap-3">
            <Skeleton className="h-32 rounded-xl" />
          </SkeletonGroup>
        </Block>
      </Page>
    );
  }
  if (!allowed || !unit) return <NotFoundScreen />;
  return (
    <Page>
      <PageHeader title={m.cash_tasks()} />
      <Block>
        <TaskList unit={unit} />
      </Block>
    </Page>
  );
}

function TaskList({ unit }: { unit: string }) {
  const query = useTasks(unit);
  const [now, setNow] = useState(Date.now);
  useEffect(() => {
    const timer = setInterval(() => setNow(Date.now()), 60000);
    return () => clearInterval(timer);
  }, []);
  if (query.isPending) return <Skeleton className="h-32 rounded-xl" />;
  if (query.isError) return <ErrorState onRetry={() => void query.refetch()} />;
  if (!query.data.length) {
    return (
      <Card pad>
        <p className="text-sm text-muted-foreground">{m.cash_empty()}</p>
      </Card>
    );
  }
  return (
    <ol className="grid min-w-0 gap-3 wrap-anywhere">
      {query.data.map((task) => {
        const since = new Date(task.since);
        const hours = Math.max(0, Math.floor((now - since.getTime()) / 3600000));
        const to = Object.hasOwn(routes, task.kind) ? routes[task.kind] : undefined;
        return (
          <li key={[task.kind, task.targetId, task.businessDate, task.since].join(":")}>
            <Card pad className="gap-2">
              <div className="flex flex-wrap items-start justify-between gap-3">
                <div className="grid min-w-0 gap-1">
                  <h2 className="font-semibold text-foreground">
                    {Object.hasOwn(labels, task.kind) ? labels[task.kind]() : m.cash_task_other()}
                  </h2>
                  <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm text-muted-foreground">
                    <span>
                      {task.businessDate
                        ? formatDate(new Date(task.businessDate))
                        : task.holderStaffId}
                    </span>
                    <span>{m.cash_since({ date: formatDateTime(since), hours })}</span>
                  </div>
                </div>
                <div className="flex flex-wrap items-center gap-2">
                  {task.kind === "handover_disputed" && task.amount === undefined ? (
                    <Badge tone="warning">{m.savings_movement_pending()}</Badge>
                  ) : (
                    task.kind !== "handover_awaiting_count" &&
                    task.amount !== undefined && (
                      <strong className="font-semibold text-foreground tabular">
                        {formatRupiah(task.amount)}
                      </strong>
                    )
                  )}
                  {to && (
                    <Button
                      variant="secondary"
                      size="sm"
                      className="pointer-coarse:min-h-11"
                      asChild
                    >
                      <Link to={to} search={true}>
                        {m.family_work_on()}
                        <ArrowRightIcon aria-hidden />
                      </Link>
                    </Button>
                  )}
                </div>
              </div>
            </Card>
          </li>
        );
      })}
    </ol>
  );
}

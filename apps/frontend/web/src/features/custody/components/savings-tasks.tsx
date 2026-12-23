import type { SavingsTaskKind } from "@cendekia/api-client/finance";
import { formatDate, formatDateTime, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Card } from "@cendekia/ui/components/card";
import { Skeleton } from "@cendekia/ui/components/skeleton";
import { useEffect, useState } from "react";

import { Block, Page, PageHeader } from "~/components/page/page";
import { ErrorState } from "~/components/states/error-state";

import { useTasks } from "../hooks/use-custody";

const labels: Record<SavingsTaskKind, () => string> = {
  handover_awaiting_count: m.cash_task_open,
  handover_disputed: m.cash_task_dispute,
  day_unclosed: m.cash_task_unclosed,
  shortage_open: m.cash_task_shortage,
  deduction_awaiting_guardian: m.cash_task_guardian,
  purpose_change_awaiting_approval: m.cash_task_change,
  purpose_payment_awaiting_approval: m.cash_task_payment,
};

export function SavingsTasks({ unit, allowed }: { unit: string | null; allowed: boolean }) {
  return (
    <Page>
      <PageHeader title={m.cash_tasks()} />
      <Block>
        {allowed && unit ? <TaskList unit={unit} /> : <p>{m.status_forbidden_title()}</p>}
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
  if (query.isPending) return <Skeleton className="h-32" />;
  if (query.isError) return <ErrorState onRetry={() => void query.refetch()} />;
  if (!query.data.length) return <Card className="p-4">{m.cash_empty()}</Card>;
  return (
    <ol className="grid min-w-0 gap-3 wrap-anywhere">
      {query.data.map((task) => {
        const since = new Date(task.since);
        const hours = Math.max(0, Math.floor((now - since.getTime()) / 3600000));
        return (
          <li key={[task.kind, task.targetId, task.businessDate, task.since].join(":")}>
            <Card className="gap-2 p-4">
              <h2 className="font-semibold">
                {Object.hasOwn(labels, task.kind) ? labels[task.kind]() : m.cash_task_other()}
              </h2>
              <span>
                {task.businessDate ? formatDate(new Date(task.businessDate)) : task.holderStaffId}
              </span>
              {task.kind === "handover_disputed" && task.amount === undefined ? (
                <span className="text-sm text-muted-foreground">
                  {m.savings_movement_pending()}
                </span>
              ) : (
                task.kind !== "handover_awaiting_count" &&
                task.amount !== undefined && (
                  <strong className="tabular">{formatRupiah(task.amount)}</strong>
                )
              )}
              <span className="text-sm text-muted-foreground">
                {m.cash_since({ date: formatDateTime(since), hours })}
              </span>
            </Card>
          </li>
        );
      })}
    </ol>
  );
}

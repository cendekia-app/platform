import type { PayoutBatch } from "@cendekia/api-client/finance";
import { formatDate, formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Progress } from "@cendekia/ui/components/progress";
import { CalendarDotsIcon } from "@phosphor-icons/react";
import type { UseQueryResult } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";

import { inOrder, statuses, totals, unfinished } from "../model/payout";

/** Finished days shown before a person asks for all of them. */
const recent = 3;

/** The payout days: what waits, what runs and how far it has got. */
export function ScheduleCard({
  query,
  onOpen,
  className,
}: {
  query: UseQueryResult<PayoutBatch[]>;
  onOpen: (id: string) => void;
  className?: string;
}) {
  const [all, showAll] = useState(false);
  const ordered = inOrder(query.data ?? []);
  const running = ordered.filter(unfinished).length;
  const shown = all ? ordered : ordered.slice(0, running + recent);
  return (
    <Card className={className}>
      <CardHeader icon={false} title={m.payout_schedule()} />
      <ListState
        query={query}
        explain={errorMessage}
        empty={
          ordered.length === 0 && query.data ? (
            <EmptyState
              icon={<CalendarDotsIcon />}
              title={m.payout_schedule_empty()}
              description={m.payout_schedule_empty_hint()}
            />
          ) : undefined
        }
      >
        {() => (
          <ul className="flex flex-col p-1.5">
            {shown.map((batch) => (
              <li key={batch.id}>
                <Day batch={batch} onOpen={() => onOpen(batch.id)} />
              </li>
            ))}
          </ul>
        )}
      </ListState>
      {shown.length < ordered.length && (
        <div className="px-4 pb-4">
          <Button variant="ghost" className="w-full" onClick={() => showAll(true)}>
            {m.payout_schedule_all({ count: ordered.length })}
          </Button>
        </div>
      )}
    </Card>
  );
}

function Day({ batch, onOpen }: { batch: PayoutBatch; onOpen: () => void }) {
  const state = statuses[batch.status];
  const sum = totals(batch.classes);
  const whole = sum.paidAmount + sum.remainingAmount;
  return (
    <button
      type="button"
      onClick={onOpen}
      className="flex w-full flex-col gap-2 rounded-lg px-3 py-3 text-left text-sm transition-colors outline-none hover:bg-subtle focus-visible:shadow-focus"
    >
      <span className="flex w-full items-start justify-between gap-3">
        <span className="min-w-0">
          <span className="block font-medium text-foreground">
            {formatDate(new Date(batch.payOn))}
          </span>
          <span className="block text-muted-foreground">
            {batch.classes.length === 1
              ? (batch.classes[0]?.className ?? m.payout_classes_count({ count: 1 }))
              : m.payout_classes_count({ count: formatNumber(batch.classes.length) })}
          </span>
        </span>
        <Badge tone={state.tone}>{state.label()}</Badge>
      </span>
      {batch.status === "open" && whole > 0 && (
        <span className="flex w-full flex-col gap-1.5">
          <Progress aria-label={m.payout_progress()} value={sum.paidAmount} max={whole} />
          <span className="text-xs text-muted-foreground tabular">
            {m.payout_progress_text({
              paid: formatRupiah(sum.paidAmount),
              total: formatRupiah(whole),
            })}
          </span>
        </span>
      )}
      {batch.status === "waiting" && whole > 0 && (
        <span className="text-xs text-muted-foreground tabular">
          {m.payout_expected({
            amount: formatRupiah(whole),
            count: formatNumber(sum.remainingCount),
          })}
        </span>
      )}
    </button>
  );
}

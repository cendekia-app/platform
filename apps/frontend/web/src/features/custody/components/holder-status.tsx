import { getHandover, listReceipts } from "@cendekia/api-client/finance";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { ErrorState } from "@cendekia/ui/components/error-state";
import { Notice } from "@cendekia/ui/components/notice";
import { ReceiptIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";

import { RouteLink } from "~/components/dashboard/route-link";

const receiptIcon = <ReceiptIcon />;

/** What became of the money just handed over; `linked` adds the way to the desk that counts it. */
export function HolderStatus({
  unit,
  id,
  linked = false,
}: {
  unit: string;
  id: string;
  linked?: boolean;
}) {
  const query = useQuery({
    queryKey: ["cash", unit, "handover", id],
    queryFn: async () => {
      const result = await getHandover(id, { headers: { "X-Unit-ID": unit } });
      if (result.status !== 200) throw new Error("Unexpected handover status");
      return result.data.status;
    },
    refetchInterval: ({ state }) =>
      state.data === "open" || state.data === "disputed" ? 15000 : false,
  });
  if (query.isError) return <ErrorState onRetry={() => void query.refetch()} />;
  if (!query.data) return null;
  const labels = {
    open: m.cs_pending,
    disputed: m.cash_task_dispute,
    closed: m.cs_counted,
    closed_short: m.cs_counted,
    closed_over: m.cs_counted,
    cancelled: m.closing_status_returned,
  };
  const tone =
    query.data === "disputed"
      ? "warning"
      : query.data === "open" || query.data === "cancelled"
        ? "info"
        : "success";
  return (
    <Notice
      tone={tone}
      title={labels[query.data]()}
      action={
        linked && (
          <RouteLink route="/savings/handovers" className="text-sm font-medium text-primary-ink">
            {m.cash_open_handovers()}
          </RouteLink>
        )
      }
    />
  );
}

// The receipt API applies the teacher's current class relation. Keep student details out of the status view.
export function ClassCounts({ unit }: { unit: string }) {
  const query = useQuery({
    queryKey: ["cash", unit, "class-counts"],
    queryFn: async () => {
      const result = await listReceipts({ limit: 100 }, { headers: { "X-Unit-ID": unit } });
      if (result.status !== 200) throw new Error("Unexpected receipt status");
      const groups = new Map<
        string,
        { name: string; date: string; counted: boolean; count: number }
      >();
      for (const row of result.data.items) {
        if (
          !row.className ||
          row.channel !== "collective" ||
          !row.issuedOn ||
          (row.currentStatus !== "credited" && row.currentStatus !== "pending")
        )
          continue;
        const counted = row.currentStatus === "credited";
        const key = JSON.stringify([row.className, row.issuedOn, counted]);
        const group = groups.get(key) ?? {
          name: row.className,
          date: row.issuedOn,
          counted,
          count: 0,
        };
        group.count++;
        groups.set(key, group);
      }
      return Array.from(groups.entries());
    },
  });
  if (query.isError) return <ErrorState onRetry={() => void query.refetch()} />;
  if (!query.data?.length) return null;
  return (
    <Card>
      <CardHeader
        icon={receiptIcon}
        title={m.cash_recent_receipts()}
        description={m.cash_recent_receipts_scope()}
      />
      <ul className="divide-y px-5 pb-2 text-sm">
        {query.data.map(([key, row]) => (
          <li key={key} className="flex flex-wrap items-center gap-x-3 gap-y-1 py-3">
            <div className="min-w-24 flex-1">
              <p className="font-medium">{row.name}</p>
              <p className="text-muted-foreground">{formatDate(new Date(row.date))}</p>
            </div>
            <span className="text-muted-foreground tabular">
              {m.cash_receipt_count({ count: row.count })}
            </span>
            <Badge tone={row.counted ? "success" : "warning"}>
              {row.counted ? m.cs_counted() : m.cs_pending()}
            </Badge>
          </li>
        ))}
      </ul>
    </Card>
  );
}

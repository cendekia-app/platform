import { getHandover, listReceipts } from "@cendekia/api-client/finance";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Card } from "@cendekia/ui/components/card";
import { useQuery } from "@tanstack/react-query";

import { Notice } from "~/components/feedback/notice";
import { ErrorState } from "~/components/states/error-state";

export function HolderStatus({ unit, id }: { unit: string; id: string }) {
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
    <output className="block">
      <Notice tone={tone} title={labels[query.data]()} />
    </output>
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
          (row.lineStatus !== "credited" && row.lineStatus !== "pending")
        )
          continue;
        const counted = row.lineStatus === "credited";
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
    <Card className="gap-3 p-4 sm:p-5">
      <h2 className="text-base font-semibold text-foreground">{m.cash_recent_receipts()}</h2>
      <ul className="divide-y text-sm">
        {query.data.map(([key, row]) => (
          <li key={key} className="py-2 first:pt-0 last:pb-0">
            <p className="text-foreground">
              {row.name}, {formatDate(new Date(row.date))},{" "}
              {row.counted ? m.cs_counted() : m.cs_pending()} ({row.count})
            </p>
          </li>
        ))}
      </ul>
    </Card>
  );
}

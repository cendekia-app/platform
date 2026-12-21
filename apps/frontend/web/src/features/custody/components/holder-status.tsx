import { getHandover, listReceipts } from "@cendekia/api-client/finance";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Card } from "@cendekia/ui/components/card";
import { useQuery } from "@tanstack/react-query";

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
  return <output>{labels[query.data]()}</output>;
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
    <Card className="gap-2 p-4">
      <h2 className="font-semibold">{m.cash_recent_receipts()}</h2>
      {query.data.map(([key, row]) => (
        <p key={key}>
          {row.name} · {formatDate(new Date(row.date))} ·{" "}
          {row.counted ? m.cs_counted() : m.cs_pending()} ({row.count})
        </p>
      ))}
    </Card>
  );
}

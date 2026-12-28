import type { Grant, GrantRecord } from "@cendekia/api-client/quality";
import { formatDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Card } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";

import { moved, recordMark, recordName } from "../model/grant";

/** The cash book, the newest day first, with the balance after each line. */
export function RecordsCard({
  grant,
  onOpen,
}: {
  grant: Grant;
  onOpen: (record: GrantRecord) => void;
}) {
  if (grant.records.length === 0)
    return (
      <Card>
        <EmptyState title={m.bos_records_none()} description={m.bos_records_none_hint()} />
      </Card>
    );
  return (
    <Card>
      <DataList
        columns={[
          { label: m.acc_memo(), main: true },
          { label: m.acc_proof(), width: "w-32", hide: "@2xl" },
          { label: m.acc_amount(), width: "w-36", align: "right", strong: true },
          { label: m.acc_balance(), width: "w-36", align: "right", hide: "@xl" },
        ]}
        rows={grant.records.toReversed().map((record) => {
          const mark = recordMark(record);
          const amount = moved(record);
          return {
            key: record.id,
            onClick: () => onOpen(record),
            cells: [
              <span key="name" className="min-w-0 wrap-anywhere">
                <span className="block">{recordName(record, grant.items)}</span>
                <span className="block text-sm font-normal text-muted-foreground">
                  {formatDate(new Date(record.day), { month: "short" })}
                </span>
                {mark && <Badge className="mt-1">{mark}</Badge>}
              </span>,
              record.proof || "–",
              `${amount < 0 ? "−" : "+"}${formatRupiah(Math.abs(amount))}`,
              formatRupiah(record.balance),
            ],
          };
        })}
      />
    </Card>
  );
}

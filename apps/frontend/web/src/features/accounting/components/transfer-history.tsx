import type { UnitTransfer } from "@cendekia/api-client/accounting";
import { formatDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardFooter, CardHeader } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Fragment } from "react";

import { transferMark } from "../model/transfers";

/** Everything sent and received, newest first. */
export function TransferHistory({
  items,
  onOpen,
  onMore,
  loading,
}: {
  items: readonly UnitTransfer[];
  onOpen: (transfer: UnitTransfer) => void;
  onMore?: () => void;
  loading: boolean;
}) {
  if (items.length === 0)
    return (
      <Card>
        <EmptyState title={m.acc_move_none()} description={m.acc_move_none_hint()} />
      </Card>
    );
  return (
    <Card>
      <CardHeader title={m.acc_move_history()} />
      <DataList
        columns={[
          { label: m.acc_move_other(), main: true },
          { label: m.acc_day(), width: "w-32", hide: "@2xl" },
          { label: m.acc_move_status(), width: "w-40" },
          { label: m.acc_amount(), width: "w-36", align: "right", strong: true },
        ]}
        rows={items.map((one) => {
          const mark = transferMark(one);
          const state = <Badge tone={mark.tone}>{mark.text}</Badge>;
          return {
            key: one.id,
            onClick: () => onOpen(one),
            cells: [
              <span key="name" className="min-w-0 wrap-anywhere">
                <span className="block">
                  {one.out
                    ? m.acc_move_to_name({ name: one.other.name })
                    : m.acc_move_from_name({ name: one.other.name })}
                </span>
                <span className="block text-sm font-normal text-muted-foreground">{one.memo}</span>
                {/* The list drops its status column on a phone. */}
                <span className="mt-1 block @sm:hidden">{state}</span>
              </span>,
              formatDate(new Date(one.day), { month: "short" }),
              <Fragment key="state">{state}</Fragment>,
              `${one.out ? "−" : "+"}${formatRupiah(one.amount)}`,
            ],
          };
        })}
      />
      {onMore && (
        <CardFooter>
          <Button className="mx-auto" loading={loading} onClick={onMore}>
            {m.acc_move_older()}
          </Button>
        </CardFooter>
      )}
    </Card>
  );
}

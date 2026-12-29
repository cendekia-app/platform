import type { Contribution } from "@cendekia/api-client/accounting";
import { formatCalendarMonth, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Select } from "@cendekia/ui/components/select";
import { useState } from "react";

import { monthOf } from "../model/months";
import { askedMonths, askedText, standingMark } from "../model/transfers";

/** What the office asks and what each school sent for one month. */
export function AskedCard({
  items,
  today,
  onOpen,
  onAsk,
}: {
  items: readonly Contribution[];
  today: string;
  onOpen: (one: Contribution) => void;
  onAsk?: () => void;
}) {
  const months = askedMonths(items);
  const [picked, pick] = useState<string>();
  const month = picked ?? months[0] ?? monthOf(today);
  return (
    <Card>
      <CardHeader
        title={m.acc_due_asked()}
        actions={
          months.length > 0 && (
            <Select
              aria-label={m.acc_due_month()}
              className="w-44"
              value={month}
              onValueChange={pick}
              options={months.map((value) => ({ value, label: formatCalendarMonth(value) }))}
            />
          )
        }
      />
      {items.length === 0 ? (
        <EmptyState
          title={m.acc_due_none()}
          description={m.acc_due_none_hint()}
          action={onAsk && <Button onClick={onAsk}>{m.acc_due_ask()}</Button>}
        />
      ) : (
        <DataList
          columns={[
            { label: m.acc_due_school(), main: true },
            { label: m.acc_due_amount(), width: "w-52", hide: "@2xl" },
            { label: m.acc_due_sent(), width: "w-32", align: "right" },
            { label: m.acc_move_status(), width: "w-36", strong: true },
          ]}
          rows={items.map((one) => {
            const paid = one.months.find((row) => monthOf(row.month) === month);
            const mark = paid && standingMark(paid, one.share, today);
            return {
              key: one.id,
              onClick: () => onOpen(one),
              cells: [
                <span key="name" className="min-w-0 wrap-anywhere">
                  <span className="block">{one.other.name}</span>
                  <span className="block text-sm font-normal text-muted-foreground">
                    {one.name}
                  </span>
                </span>,
                askedText(one),
                paid ? formatRupiah(paid.sent) : "–",
                mark ? <Badge tone={mark.tone}>{mark.text}</Badge> : "–",
              ],
            };
          })}
        />
      )}
    </Card>
  );
}

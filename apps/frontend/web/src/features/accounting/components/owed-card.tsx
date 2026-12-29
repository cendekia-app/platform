import type { Contribution } from "@cendekia/api-client/accounting";
import { formatCalendarMonth, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { HandCoinsIcon } from "@phosphor-icons/react";

import { monthOf } from "../model/months";
import { askedText, left, owed, type Owed } from "../model/transfers";

/** What the school owes the foundation, the oldest month first, each one tap away from being sent. */
export function OwedCard({
  items,
  today,
  onSend,
}: {
  items: readonly Contribution[];
  today: string;
  onSend?: (owed: Owed) => void;
}) {
  const rows = owed(items, today);
  return (
    <Card>
      <CardHeader icon={<HandCoinsIcon aria-hidden />} title={m.acc_due_to_pay()} />
      <p className="px-5 text-sm text-pretty text-muted-foreground">
        {items.map((one) => `${one.name}: ${askedText(one)}`).join(". ")}
      </p>
      {rows.length === 0 ? (
        <p className="px-5 pt-2 pb-5 font-medium">{m.acc_due_all_paid()}</p>
      ) : (
        <ul className="divide-y px-5 pb-2">
          {rows.map((row) => {
            const { contribution, month } = row;
            const { name } = contribution;
            const when = formatCalendarMonth(monthOf(month.month));
            return (
              <li
                key={`${contribution.id}-${month.month}`}
                className="flex items-center gap-4 py-3"
              >
                <span className="flex min-w-0 flex-1 flex-col gap-x-4 sm:flex-row sm:items-center">
                  <span className="min-w-0 flex-1">
                    <span className="block font-medium">{when}</span>
                    <span className="block text-sm text-muted-foreground">
                      {month.sent
                        ? m.acc_due_so_far({ name, amount: formatRupiah(month.sent) })
                        : name}
                    </span>
                  </span>
                  <span className="font-semibold whitespace-nowrap tabular">
                    {formatRupiah(left(month))}
                  </span>
                </span>
                {onSend && (
                  <Button
                    aria-label={m.acc_due_send_month({ name, month: when })}
                    onClick={() => onSend(row)}
                  >
                    {m.acc_due_send()}
                  </Button>
                )}
              </li>
            );
          })}
        </ul>
      )}
    </Card>
  );
}

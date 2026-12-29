import type { Contribution } from "@cendekia/api-client/accounting";
import { formatCalendarMonth, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { DataList } from "@cendekia/ui/components/data-list";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";

import { Facts } from "~/components/display/fact-list";

import { monthOf } from "../model/months";
import { askedText, standingMark } from "../model/transfers";

/** One contribution with a year of its months. */
export function ContributionSheet({
  one,
  today,
  onEnd,
  onClose,
}: {
  one: Contribution;
  today: string;
  onEnd?: () => void;
  onClose: () => void;
}) {
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle>{one.name}</SheetTitle>
        </SheetHeader>
        <SheetBody>
          <Facts
            items={[
              { label: m.acc_due_school(), value: one.other.name },
              { label: m.acc_due_amount(), value: askedText(one) },
              { label: m.acc_due_first(), value: formatCalendarMonth(monthOf(one.firstMonth)) },
              ...(one.lastMonth
                ? [{ label: m.acc_due_last(), value: formatCalendarMonth(monthOf(one.lastMonth)) }]
                : []),
            ]}
          />
          <DataList
            className="-mx-4 mt-4"
            columns={[
              { label: m.acc_due_month(), main: true },
              { label: m.acc_due_sent(), width: "w-28", align: "right" },
              { label: m.acc_move_status(), width: "w-36", strong: true },
            ]}
            rows={one.months.map((month) => {
              const mark = standingMark(month, one.share, today);
              return {
                key: month.month,
                cells: [
                  formatCalendarMonth(monthOf(month.month)),
                  formatRupiah(month.sent),
                  <Badge key="state" tone={mark.tone}>
                    {mark.text}
                  </Badge>,
                ],
              };
            })}
          />
        </SheetBody>
        {onEnd && !one.lastMonth && (
          <SheetFooter>
            <Button className="sm:ml-auto" onClick={onEnd}>
              {m.acc_due_end()}
            </Button>
          </SheetFooter>
        )}
      </SheetContent>
    </Sheet>
  );
}

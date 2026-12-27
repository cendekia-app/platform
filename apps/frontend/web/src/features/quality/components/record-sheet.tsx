import type { Grant, GrantRecord } from "@cendekia/api-client/quality";
import { formatDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";

import { Facts } from "~/components/display/fact-list";

import { moved, recordMark, recordName } from "../model/grant";

/** One line of the cash book beside the list, with the way to cancel it. */
export function RecordSheet({
  grant,
  record,
  onCancel,
  onClose,
}: {
  grant: Grant;
  record: GrantRecord;
  onCancel?: () => void;
  onClose: () => void;
}) {
  const mark = recordMark(record);
  const amount = moved(record);
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle>{recordName(record, grant.items)}</SheetTitle>
        </SheetHeader>
        <SheetBody>
          {mark && <Badge className="mb-3">{mark}</Badge>}
          <Facts
            items={[
              {
                label: amount < 0 ? m.bos_out() : m.bos_in(),
                value: formatRupiah(Math.abs(amount)),
                strong: true,
              },
              { label: m.acc_day(), value: formatDate(new Date(record.day)) },
              { label: m.acc_proof(), value: record.proof || "–" },
              ...(record.itemId
                ? [
                    { label: m.bos_party(), value: record.party },
                    { label: m.bos_paid_by(), value: record.cash ? m.bos_cash() : m.bos_bank() },
                  ]
                : []),
              { label: m.acc_balance(), value: formatRupiah(record.balance) },
              ...(record.reason ? [{ label: m.grd_reason(), value: record.reason }] : []),
            ]}
          />
        </SheetBody>
        {onCancel && (
          <SheetFooter>
            <Button className="sm:ml-auto" variant="danger" onClick={onCancel}>
              {m.acc_cancel_action()}
            </Button>
          </SheetFooter>
        )}
      </SheetContent>
    </Sheet>
  );
}

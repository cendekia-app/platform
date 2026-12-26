import type { Payout } from "@cendekia/api-client/finance";
import { formatDateTime, type TimeZone } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Button } from "@cendekia/ui/components/button";
import { DetailHeader } from "@cendekia/ui/components/detail-header";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { Tag } from "@cendekia/ui/components/tag";
import { PrinterIcon } from "@phosphor-icons/react";

import { Money } from "~/components/dashboard/money";
import { Facts } from "~/components/display/fact-list";
import { Failure } from "~/components/forms/form-sheet";

import { useReceipt } from "../hooks/use-receipt";
import { reasons } from "../model/payout";

/** One payment that was made, with its receipt. */
export function PaidSheet({
  unit,
  payout,
  timeZone,
  onClose,
}: {
  unit: string;
  payout: Payout;
  timeZone: TimeZone;
  onClose: () => void;
}) {
  const receipt = useReceipt(unit, payout);
  return (
    <Sheet open onOpenChange={(visible) => !visible && onClose()}>
      <SheetContent aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle>{m.payout_paid_title()}</SheetTitle>
        </SheetHeader>
        <SheetBody>
          <div className="@container flex flex-col gap-4">
            <DetailHeader
              visual={<Avatar name={payout.studentName ?? "-"} size="lg" aria-hidden />}
              title={payout.studentName ?? "-"}
              facts={payout.className && <Tag>{payout.className}</Tag>}
              figure={<Money value={payout.amount} size="lg" />}
              figureLabel={m.withdrawal_col_amount()}
            />
            <Facts
              items={[
                { label: m.payout_col_receipt(), value: payout.receiptNumber },
                {
                  label: m.payout_col_paid_at(),
                  value: formatDateTime(new Date(payout.paidAt), { timeZone }),
                },
                { label: m.payout_paid_by(), value: payout.paidByName ?? "-" },
                { label: m.payout_col_reason(), value: reasons[payout.reason]() },
                {
                  label: m.payout_account(),
                  value: payout.closedAccount
                    ? m.payout_account_closed()
                    : m.payout_account_stays(),
                },
              ]}
            />
          </div>
          <Failure text={receipt.failed ? m.error_unexpected() : undefined} />
        </SheetBody>
        <SheetFooter>
          <Button variant="primary" className="sm:ml-auto" onClick={() => void receipt.download()}>
            <PrinterIcon aria-hidden />
            {m.withdrawal_print_receipt()}
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  );
}

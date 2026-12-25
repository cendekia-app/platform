import type { PaySlip } from "@cendekia/api-client/payroll";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { PencilSimpleIcon, PrinterIcon } from "@phosphor-icons/react";

import { SlipFacts } from "./slip-facts";

/** The pay of one person in a month, read beside the list. */
export function SlipSheet({
  slip,
  onEdit,
  onPrint,
  onClose,
}: {
  slip: PaySlip;
  /** Absent once the month was submitted. */
  onEdit?: () => void;
  onPrint: () => void;
  onClose: () => void;
}) {
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle>{slip.name}</SheetTitle>
        </SheetHeader>
        <SheetBody>
          <SlipFacts slip={slip} />
        </SheetBody>
        <SheetFooter>
          <Button onClick={onPrint}>
            <PrinterIcon aria-hidden />
            {m.pay_print()}
          </Button>
          {onEdit && (
            <Button variant="primary" onClick={onEdit}>
              <PencilSimpleIcon aria-hidden />
              {m.pay_edit_slip()}
            </Button>
          )}
        </SheetFooter>
      </SheetContent>
    </Sheet>
  );
}

import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { useState } from "react";

import { presetPeriod, validPeriod, type Period } from "~/lib/period";

/** Asks which dates the printed passbook covers, when none of the named periods fits. */
export function PassbookDates({
  today,
  printing,
  onPrint,
  onClose,
}: {
  today: string;
  printing: boolean;
  onPrint: (period: Period) => void;
  onClose: () => void;
}) {
  const [period, setPeriod] = useState(() => presetPeriod("month", today));
  const valid = validPeriod(period, today);
  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{m.savings_accounts_print_full()}</DialogTitle>
          <DialogDescription>{m.savings_accounts_period()}</DialogDescription>
        </DialogHeader>
        <DialogBody className="grid gap-3 sm:grid-cols-2">
          <DatePicker
            label={m.savings_accounts_from()}
            today={today}
            max={period.to}
            value={period.from}
            invalid={!valid}
            onChange={(from) => setPeriod((current) => ({ ...current, from }))}
          />
          <DatePicker
            label={m.savings_accounts_to()}
            today={today}
            min={period.from}
            max={today}
            value={period.to}
            invalid={!valid}
            onChange={(to) => setPeriod((current) => ({ ...current, to }))}
          />
        </DialogBody>
        <DialogFooter>
          <Button variant="ghost" onClick={onClose}>
            {m.savings_accounts_cancel()}
          </Button>
          <Button
            variant="primary"
            disabled={!valid}
            loading={printing}
            onClick={() => onPrint(period)}
          >
            {m.savings_accounts_print()}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

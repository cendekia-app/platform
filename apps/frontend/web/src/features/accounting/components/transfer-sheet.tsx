import type { UnitTransfer } from "@cendekia/api-client/accounting";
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

import { paysText, transferMark, undoable } from "../model/transfers";

const undoLabel = {
  cancel: m.acc_move_cancel,
  receipt: m.acc_move_undo,
  refusal: m.acc_move_undo_refusal,
};

const day = (iso: string) => formatDate(new Date(iso));

/** One transfer with its two days, and the way back for the unit that made a mistake. */
export function TransferSheet({
  transfer,
  onUndo,
  onClose,
}: {
  transfer: UnitTransfer;
  onUndo?: () => void;
  onClose: () => void;
}) {
  const { out, other, amount, memo, proof, receivedOn, reason } = transfer;
  const mark = transferMark(transfer);
  const undo = undoable(transfer);
  const pays = paysText(transfer);
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle>{m.acc_move_detail({ amount: formatRupiah(amount) })}</SheetTitle>
        </SheetHeader>
        <SheetBody>
          <Badge className="mb-3" tone={mark.tone}>
            {mark.text}
          </Badge>
          <Facts
            items={[
              { label: out ? m.acc_move_to() : m.acc_move_from(), value: other.name },
              { label: m.acc_memo(), value: memo },
              ...(pays ? [{ label: m.acc_move_pays(), value: pays }] : []),
              { label: m.acc_move_sent_on(), value: day(transfer.day) },
              ...(receivedOn ? [{ label: m.acc_move_received_on(), value: day(receivedOn) }] : []),
              { label: m.acc_proof(), value: proof || "–" },
              ...(reason ? [{ label: m.grd_reason(), value: reason }] : []),
            ]}
          />
        </SheetBody>
        {onUndo && undo && (
          <SheetFooter>
            <Button
              className="sm:ml-auto"
              variant={undo === "refusal" ? "secondary" : "danger"}
              onClick={onUndo}
            >
              {undoLabel[undo]()}
            </Button>
          </SheetFooter>
        )}
      </SheetContent>
    </Sheet>
  );
}

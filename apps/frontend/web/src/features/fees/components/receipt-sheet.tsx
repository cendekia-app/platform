import type { FeeReceipt } from "@cendekia/api-client/finance";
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
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";

import { receipt } from "../hooks/fees-api";
import { useRecordAgain } from "../hooks/use-record-again";
import type { Access } from "../model/access";
import { CorrectionSheet, type CorrectionTarget } from "./correction-sheet";
import { useRefresh } from "./fee-list";
import { PrintButton } from "./print-button";
import { ReceiptView } from "./receipt-view";

/** What taking this receipt back means: one payment, a whole family's session, or a contribution. */
function reversalOf(row: FeeReceipt): CorrectionTarget | undefined {
  if (row.reversed) return undefined;
  const label = row.number;
  if (row.sessionId)
    return {
      kind: "payment_session_reversal",
      id: row.sessionId,
      paymentId: row.paymentId,
      label,
    };
  if (row.kind === "payment" && row.paymentId)
    return { kind: "payment_reversal", id: row.paymentId, label };
  if (row.kind === "contribution" && row.contributionId)
    return { kind: "contribution_reversal", id: row.contributionId, label };
  return undefined;
}

export function ReceiptSheet({
  unit,
  id,
  can,
  onClose,
}: {
  unit: string;
  id: string;
  can: Access;
  onClose: () => void;
}) {
  const refresh = useRefresh(unit);
  const again = useRecordAgain();
  const [correcting, setCorrecting] = useState<CorrectionTarget>();
  const query = useQuery({
    queryKey: ["fees", unit, "receipt", id],
    queryFn: () => receipt(unit, id),
    gcTime: 0,
  });
  const reversal = can.correct && query.data ? reversalOf(query.data) : undefined;
  const held = can.pay && query.data?.awaitsReplacement;
  if (correcting)
    return (
      <CorrectionSheet
        unit={unit}
        target={correcting}
        onClose={() => setCorrecting(undefined)}
        onSent={() => {
          refresh();
          onClose();
        }}
      />
    );
  return (
    <Sheet open onOpenChange={(visible) => !visible && onClose()}>
      <SheetContent aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle>{m.fee_receipts()}</SheetTitle>
        </SheetHeader>
        <SheetBody>
          <ListState query={query} explain={errorMessage}>
            {(row) => <ReceiptView receipt={row} />}
          </ListState>
        </SheetBody>
        {query.data && (
          <SheetFooter>
            {reversal && (
              <Button variant="ghost" onClick={() => setCorrecting(reversal)}>
                {m.fee_correct_payment()}
              </Button>
            )}
            <PrintButton unit={unit} id={id} number={query.data.number} primary={!held} />
            {held && (
              <Button variant="primary" onClick={() => again(id)}>
                {m.fee_again()}
              </Button>
            )}
          </SheetFooter>
        )}
      </SheetContent>
    </Sheet>
  );
}

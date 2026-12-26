import type { FeePayment } from "@cendekia/api-client/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { CheckCircleIcon } from "@heroicons/react/20/solid";
import { useEffect, useRef } from "react";

import { sum } from "../model/payment";
import { PrintButton } from "./print-button";

export type Saved = { payments: FeePayment[]; names: Map<string, string> };

/** The payment is in the books: hand over the receipts, then the next family. */
export function PaymentDone({
  unit,
  saved,
  onNext,
  nextLabel = m.fee_new_payment(),
}: {
  unit: string;
  saved: Saved;
  onNext: () => void;
  nextLabel?: string;
}) {
  const title = useRef<HTMLHeadingElement>(null);
  useEffect(() => title.current?.focus(), []);
  const { payments, names } = saved;
  return (
    <Card className="mx-auto w-full max-w-xl gap-6 p-5 sm:p-6">
      <div className="flex flex-col items-center gap-2 text-center">
        <CheckCircleIcon aria-hidden className="size-10 text-success" />
        <h2 ref={title} tabIndex={-1} className="text-lg font-semibold outline-none">
          {m.fee_payment_saved()}
        </h2>
        <strong className="text-2xl font-semibold tabular">
          {formatRupiah(sum(payments.map(({ amount }) => amount)))}
        </strong>
      </div>
      <ul className="divide-y rounded-lg border">
        {payments.map((payment) => (
          <li key={payment.id} className="flex flex-wrap items-center gap-3 px-3 py-3 text-sm">
            <span className="flex min-w-0 flex-1 basis-40 flex-col">
              <span className="font-medium wrap-anywhere">{names.get(payment.studentId)}</span>
              <span className="text-muted-foreground tabular">{formatRupiah(payment.amount)}</span>
            </span>
            <PrintButton unit={unit} id={payment.receiptId} />
          </li>
        ))}
      </ul>
      <Button variant="primary" onClick={onNext}>
        {nextLabel}
      </Button>
    </Card>
  );
}

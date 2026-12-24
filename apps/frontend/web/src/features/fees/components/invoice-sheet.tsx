import type { FeeInvoice, FeePayment } from "@cendekia/api-client/finance";
import { formatRupiah } from "@cendekia/i18n";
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
import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { Facts, type Fact } from "~/components/display/fact-list";

import { invoice } from "../hooks/fees-api";
import type { Access } from "../model/access";
import { dayText, shortDay } from "../model/periods";
import { channels } from "../model/words";
import { CorrectionSheet } from "./correction-sheet";
import { useRefresh } from "./fee-list";
import { InvoiceBadge } from "./invoice-badge";
import { ReceiptSheet } from "./receipt-sheet";

/** One bill: what was charged, what came off, what was paid, and the next step. */
export function InvoiceSheet({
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
  const [correcting, setCorrecting] = useState(false);
  const [receiptId, setReceiptId] = useState<string>();
  const query = useQuery({
    queryKey: ["fees", unit, "invoice", id],
    queryFn: () => invoice(unit, id),
    gcTime: 0,
  });
  const bill = query.data?.bill;
  if (correcting && bill)
    return (
      <CorrectionSheet
        unit={unit}
        target={{
          kind: "invoice_credit",
          id: bill.id,
          label: `${bill.title}, ${bill.studentDisplay}`,
          balance: bill.balance,
        }}
        onClose={() => setCorrecting(false)}
        onSent={() => {
          refresh();
          onClose();
        }}
      />
    );
  if (receiptId)
    return (
      <ReceiptSheet unit={unit} id={receiptId} can={can} onClose={() => setReceiptId(undefined)} />
    );
  return (
    <Sheet open onOpenChange={(visible) => !visible && onClose()}>
      <SheetContent aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle>{bill?.studentDisplay ?? m.fee_invoice_title()}</SheetTitle>
        </SheetHeader>
        <SheetBody className="flex flex-col gap-6">
          <ListState query={query} explain={errorMessage}>
            {(found) => <Bill {...found} open={can.receipts ? setReceiptId : undefined} />}
          </ListState>
        </SheetBody>
        {bill && bill.balance > 0 && (can.pay || can.correct) && (
          <SheetFooter>
            {can.correct && (
              <Button variant="ghost" onClick={() => setCorrecting(true)}>
                {m.fee_correct_invoice()}
              </Button>
            )}
            {can.pay && (
              <Button className="sm:ml-auto" variant="primary" asChild>
                <Link
                  to="/billing/payments"
                  search={(now) => ({ ...now, student: bill.studentId })}
                >
                  {m.fee_pay_now()}
                </Link>
              </Button>
            )}
          </SheetFooter>
        )}
      </SheetContent>
    </Sheet>
  );
}

function Bill({
  bill,
  payments,
  open,
}: {
  bill: FeeInvoice;
  payments: FeePayment[];
  open: ((receiptId: string) => void) | undefined;
}) {
  const less = (label: string, amount: number): Fact[] =>
    amount > 0 ? [{ label, value: `−${formatRupiah(amount)}` }] : [];
  return (
    <>
      <div className="flex flex-col gap-2">
        <span className="font-medium">{bill.title}</span>
        <div className="flex flex-wrap gap-2">
          <InvoiceBadge bill={bill} />
          {bill.earlyIssued && <Badge tone="info">{m.fee_early()}</Badge>}
        </div>
      </div>
      <Facts
        items={[
          { label: m.fee_billed(), value: formatRupiah(bill.grossAmount) },
          ...less(m.fee_relief_amount(), bill.reliefAmount),
          ...less(m.fee_credit_amount(), bill.creditAmount),
          ...less(m.fee_paid(), bill.paidAmount),
          { label: m.fee_left(), value: formatRupiah(bill.balance), strong: true },
          { label: m.fee_due(), value: dayText(bill.dueOn) },
          { label: m.fee_issued_on(), value: dayText(bill.issuedOn) },
        ]}
      />
      <section className="flex flex-col gap-2">
        <h3 className="text-sm font-semibold">{m.fee_payments()}</h3>
        {payments.length === 0 ? (
          <p className="text-sm text-muted-foreground">{m.fee_no_payments()}</p>
        ) : (
          <ul className="divide-y rounded-lg border text-sm">
            {payments.map((payment) => {
              const amount = payment.allocations
                .filter(({ feeInvoiceId }) => feeInvoiceId === bill.id)
                .reduce((all, part) => all + part.amount, 0);
              return (
                <li key={payment.id} className="flex items-center gap-3 px-3 py-2.5">
                  <span className="flex min-w-0 flex-1 flex-col">
                    <span className="font-medium tabular">{formatRupiah(amount)}</span>
                    <span className="text-xs text-muted-foreground">
                      {shortDay(payment.receivedOn)}, {channels[payment.channel]()}
                    </span>
                  </span>
                  {payment.reversed && <Badge tone="neutral">{m.fee_receipt_reversed()}</Badge>}
                  {open && (
                    <Button variant="ghost" onClick={() => open(payment.receiptId)}>
                      {m.fee_receipt_open()}
                    </Button>
                  )}
                </li>
              );
            })}
          </ul>
        )}
      </section>
    </>
  );
}

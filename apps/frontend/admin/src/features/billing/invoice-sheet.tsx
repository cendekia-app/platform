import { getConsoleInvoice, type Invoice } from "@cendekia/api-client/billing";
import { formatDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { FactGrid } from "@cendekia/ui/components/detail-header";
import { ListError, ListLoading } from "@cendekia/ui/components/list-state";
import {
  SubscriptionInvoiceBadge,
  SubscriptionInvoiceLines,
} from "@cendekia/ui/components/subscription-invoice";
import { invoiceMonths } from "@cendekia/ui/lib/subscription-invoice";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { DetailSheet, Section } from "~/components/detail-sheet";
import { consoleError, ok, readOptions } from "~/lib/console-api";

import { CancelInvoice, RecordPayment, ReversePayment } from "./invoice-forms";

type Payment = Invoice["payments"][number];
type Step = { kind: "pay" } | { kind: "cancel" } | { kind: "reverse"; payment: Payment };

/** One invoice in full: how its amount came about, what has come in, and what can still be done to it. */
export function InvoiceSheet({ id, onClose }: { id: string; onClose: () => void }) {
  const query = useQuery({
    queryKey: ["billing", "invoice", id],
    queryFn: () => ok(getConsoleInvoice(id, readOptions)),
  });
  const [step, setStep] = useState<Step>();
  const invoice = query.data;
  if (!invoice)
    return (
      <DetailSheet title={m.sub_inv_console()} onClose={onClose}>
        {query.error ? (
          <ListError message={consoleError(query.error)} onRetry={() => void query.refetch()} />
        ) : (
          <ListLoading columns={2} />
        )}
      </DetailSheet>
    );
  const done = () => setStep(undefined);
  return (
    <DetailSheet
      title={invoice.number}
      status={<SubscriptionInvoiceBadge state={invoice.state} />}
      onClose={onClose}
      actions={<Actions invoice={invoice} onStep={setStep} />}
    >
      <InvoiceFacts invoice={invoice} />
      <Section title={m.sub_inv_lines()}>
        <SubscriptionInvoiceLines lines={invoice.lines} total={invoice.total} />
      </Section>
      <Section title={m.sub_inv_payments()}>
        <Payments
          payments={invoice.payments}
          onReverse={(payment) => setStep({ kind: "reverse", payment })}
        />
      </Section>
      {step?.kind === "pay" && <RecordPayment invoice={invoice} onClose={done} />}
      {step?.kind === "cancel" && <CancelInvoice invoice={invoice} onClose={done} />}
      {step?.kind === "reverse" && (
        <ReversePayment invoice={invoice} payment={step.payment} onClose={done} />
      )}
    </DetailSheet>
  );
}

/** The next step an invoice allows; a paid or cancelled one has none. */
function Actions({ invoice, onStep }: { invoice: Invoice; onStep: (step: Step) => void }) {
  if (invoice.state === "cancelled" || invoice.state === "paid") return null;
  return (
    <>
      {invoice.paid === 0 && (
        <Button variant="ghost" onClick={() => onStep({ kind: "cancel" })}>
          {m.sub_inv_cancel()}
        </Button>
      )}
      <Button variant="primary" onClick={() => onStep({ kind: "pay" })}>
        {m.sub_inv_record()}
      </Button>
    </>
  );
}

function InvoiceFacts({ invoice }: { invoice: Invoice }) {
  const day = (on: string) => formatDate(new Date(on));
  return (
    <FactGrid
      className="@lg:grid-cols-1"
      items={[
        { label: m.console_foundation(), value: invoice.foundationName },
        { label: m.sub_inv_agreement(), value: invoice.reference },
        { label: m.sub_inv_plan(), value: invoice.planName },
        { label: m.sub_inv_months(), value: invoiceMonths(invoice) },
        { label: m.sub_inv_issued(), value: day(invoice.issuedOn) },
        { label: m.sub_inv_due(), value: day(invoice.dueOn) },
        ...(invoice.cancelReason
          ? [{ label: m.sub_inv_cancel_reason(), value: invoice.cancelReason }]
          : [
              { label: m.sub_inv_received(), value: formatRupiah(invoice.paid) },
              { label: m.sub_inv_left(), value: formatRupiah(invoice.total - invoice.paid) },
            ]),
      ]}
    />
  );
}

function Payments({
  payments,
  onReverse,
}: {
  payments: Payment[];
  onReverse: (payment: Payment) => void;
}) {
  if (!payments.length)
    return <p className="text-sm text-muted-foreground">{m.sub_inv_payments_none()}</p>;
  const taken = new Set(payments.map(({ reverses }) => reverses));
  return (
    <ul className="divide-y text-sm">
      {payments.map((payment) => (
        <li key={payment.id} className="flex items-center gap-3 py-2.5">
          <span className="grid min-w-0 flex-1 gap-0.5">
            <span className="font-medium tabular">{formatRupiah(payment.amount)}</span>
            <span className="text-xs wrap-anywhere text-muted-foreground tabular">
              {payment.reverses
                ? payment.reason
                : `${formatDate(new Date(payment.receivedOn), { month: "short" })} · ${payment.bankReference}`}
            </span>
          </span>
          {payment.reverses ? (
            <span className="text-xs text-muted-foreground">{m.sub_inv_payment_reversal()}</span>
          ) : taken.has(payment.id) ? (
            <span className="text-xs text-muted-foreground">{m.sub_inv_payment_taken_back()}</span>
          ) : (
            <Button size="sm" variant="ghost" onClick={() => onReverse(payment)}>
              {m.sub_inv_reverse()}
            </Button>
          )}
        </li>
      ))}
    </ul>
  );
}

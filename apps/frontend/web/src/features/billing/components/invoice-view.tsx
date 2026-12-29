import type { Invoice } from "@cendekia/api-client/billing";
import { formatDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import {
  SubscriptionInvoiceBadge,
  SubscriptionInvoiceLines,
} from "@cendekia/ui/components/subscription-invoice";
import { invoiceMonths } from "@cendekia/ui/lib/subscription-invoice";
import { FileTextIcon, ListIcon, PrinterIcon, WalletIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { Facts } from "~/components/display/fact-list";
import { PrintJob } from "~/components/documents/paper";
import { BackTitle } from "~/components/page/back-title";
import { useRepositories } from "~/providers/repositories";

import type { InvoiceReader } from "../model/billing-repository";
import { InvoicePaper } from "./invoice-paper";

/** One invoice from Cendekia: what is left to pay, how the amount came about and what has arrived. */
export function InvoiceView({
  from,
  id,
  onBack,
}: {
  from: InvoiceReader;
  id: string;
  onBack: () => void;
}) {
  const { billing } = useRepositories();
  const [printing, print] = useState(false);
  const query = useQuery({
    queryKey: ["subscription", from, "invoice", id],
    queryFn: () => billing.invoice(from, id),
  });
  const invoice = query.data;
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={
          <BackTitle back={m.sub_inv_back()} onBack={onBack}>
            {invoice?.number ?? m.sub_inv()}
          </BackTitle>
        }
        actions={
          <Button disabled={!invoice} onClick={() => print(true)}>
            <PrinterIcon aria-hidden />
            {m.sub_inv_print()}
          </Button>
        }
      />
      {invoice ? (
        <InvoiceCards invoice={invoice} />
      ) : (
        <Block>
          <Card>
            <ListState query={query} explain={errorMessage}>
              {() => null}
            </ListState>
          </Card>
        </Block>
      )}
      {invoice && printing && (
        <PrintJob onDone={() => print(false)}>
          <InvoicePaper invoice={invoice} />
        </PrintJob>
      )}
    </Page>
  );
}

function InvoiceCards({ invoice }: { invoice: Invoice }) {
  const left = invoice.total - invoice.paid;
  const due = invoice.state !== "paid" && invoice.state !== "cancelled";
  return (
    <Block className="grid items-start gap-3 @4xl:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
      <Card className="@4xl:order-2">
        <CardHeader
          icon={<FileTextIcon />}
          title={due ? m.sub_inv_left() : m.sub_inv_total()}
          actions={<SubscriptionInvoiceBadge state={invoice.state} />}
        />
        <CardBody className="flex flex-col gap-3">
          <p className="text-3xl font-semibold tracking-tight tabular">
            {formatRupiah(due ? left : invoice.total)}
          </p>
          {due && <p className="text-sm text-muted-foreground">{m.sub_inv_how()}</p>}
          <Facts
            items={[
              { label: m.sub_inv_due(), value: formatDate(invoice.dueOn) },
              { label: m.sub_inv_months(), value: invoiceMonths(invoice) },
              { label: m.sub_inv_issued(), value: formatDate(invoice.issuedOn) },
              { label: m.sub_inv_for(), value: invoice.foundationName },
              { label: m.sub_inv_agreement(), value: invoice.reference },
              { label: m.sub_inv_plan(), value: invoice.planName },
              ...(invoice.cancelReason
                ? [{ label: m.sub_inv_cancel_reason(), value: invoice.cancelReason }]
                : []),
            ]}
          />
        </CardBody>
      </Card>
      <div className="grid gap-3 @4xl:order-1">
        <Card>
          <CardHeader icon={<ListIcon />} title={m.sub_inv_lines()} />
          <CardBody>
            <SubscriptionInvoiceLines lines={invoice.lines} total={invoice.total} />
          </CardBody>
        </Card>
        <Card>
          <CardHeader icon={<WalletIcon />} title={m.sub_inv_payments()} />
          <CardBody>
            {invoice.payments.length ? (
              <ul className="divide-y text-sm">
                {invoice.payments.map(({ id, amount, receivedOn, bankReference, reverses }) => (
                  <li key={id} className="flex items-start justify-between gap-4 py-2.5">
                    <span className="grid min-w-0 gap-0.5">
                      <span>
                        {reverses ? m.sub_inv_payment_reversal() : formatDate(receivedOn)}
                      </span>
                      <span className="text-xs text-muted-foreground">{bankReference}</span>
                    </span>
                    <span className="shrink-0 font-medium tabular">{formatRupiah(amount)}</span>
                  </li>
                ))}
              </ul>
            ) : (
              <p className="text-sm text-muted-foreground">{m.sub_inv_payments_none()}</p>
            )}
          </CardBody>
        </Card>
      </div>
    </Block>
  );
}

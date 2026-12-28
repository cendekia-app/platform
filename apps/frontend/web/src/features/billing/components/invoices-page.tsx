import type { InvoiceSummary } from "@cendekia/api-client/billing";
import { formatDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DataList, type DataRow } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { SubscriptionInvoiceBadge } from "@cendekia/ui/components/subscription-invoice";
import { invoiceMonths } from "@cendekia/ui/lib/subscription-invoice";
import {
  CheckCircleIcon,
  ClockCounterClockwiseIcon,
  FileIcon,
  WalletIcon,
} from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { parseAsString, useQueryState } from "nuqs";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { useRepositories } from "~/providers/repositories";

import type { InvoiceReader } from "../model/billing-repository";
import { splitInvoices } from "../model/invoices";
import { InvoiceView } from "./invoice-view";

/** What the foundation owes Cendekia and what it has paid (spec 0051 UX-002). */
export function InvoicesPage({ from }: { from: InvoiceReader }) {
  const [opened, open] = useQueryState("invoice", parseAsString.withOptions({ history: "push" }));
  if (opened) return <InvoiceView from={from} id={opened} onBack={() => void open(null)} />;
  return (
    <Page>
      <PageHeader title={m.sub_inv()} />
      <Invoices from={from} onOpen={(id) => void open(id)} />
    </Page>
  );
}

function Invoices({ from, onOpen }: { from: InvoiceReader; onOpen: (id: string) => void }) {
  const { billing } = useRepositories();
  const query = useQuery({
    queryKey: ["subscription", from, "invoices"],
    queryFn: () => billing.invoices(from),
  });
  if (!query.data?.length)
    return (
      <Block>
        <Card>
          <ListState query={query} explain={errorMessage}>
            {() => (
              <EmptyState
                icon={<FileIcon />}
                title={m.sub_inv_none()}
                description={m.sub_inv_none_school()}
              />
            )}
          </ListState>
        </Card>
      </Block>
    );
  const { due, done } = splitInvoices(query.data);
  return (
    <>
      <Block>
        <Card>
          <CardHeader icon={<WalletIcon />} title={m.sub_inv_to_pay()} />
          {due.length ? (
            <InvoiceRows
              invoices={due}
              amount={{ label: m.sub_inv_left(), of: ({ total, paid }) => total - paid }}
              onOpen={onOpen}
            />
          ) : (
            <EmptyState icon={<CheckCircleIcon />} title={m.sub_inv_nothing_due()} />
          )}
        </Card>
      </Block>
      {done.length > 0 && (
        <Block>
          <Card>
            <CardHeader icon={<ClockCounterClockwiseIcon />} title={m.sub_inv_history()} />
            <InvoiceRows
              invoices={done}
              amount={{ label: m.sub_inv_total(), of: ({ total }) => total }}
              onOpen={onOpen}
            />
          </Card>
        </Block>
      )}
    </>
  );
}

function InvoiceRows({
  invoices,
  amount,
  onOpen,
}: {
  invoices: InvoiceSummary[];
  amount: { label: string; of: (invoice: InvoiceSummary) => number };
  onOpen: (id: string) => void;
}) {
  const row = (invoice: InvoiceSummary): DataRow => {
    const day = formatDate(new Date(invoice.dueOn), { month: "short" });
    return {
      key: invoice.id,
      onClick: () => onOpen(invoice.id),
      cells: [
        <span key="months" className="flex min-w-0 flex-col gap-0.5">
          <span className="wrap-anywhere">{invoiceMonths(invoice)}</span>
          <span className="text-xs font-normal text-muted-foreground tabular">
            {invoice.number}
          </span>
          <span className="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs font-normal text-muted-foreground @xl:hidden">
            <SubscriptionInvoiceBadge state={invoice.state} />
            {m.sub_inv_due_on({ date: day })}
          </span>
        </span>,
        day,
        <SubscriptionInvoiceBadge key="state" state={invoice.state} />,
        formatRupiah(amount.of(invoice)),
      ],
    };
  };
  return (
    <DataList
      columns={[
        { label: m.sub_inv_months(), main: true },
        { label: m.sub_inv_due(), width: "w-32", hide: "@xl" },
        { label: m.sub_inv_status(), width: "w-40", hide: "@xl" },
        { label: amount.label, width: "w-28", align: "right", strong: true },
      ]}
      rows={invoices.map(row)}
    />
  );
}

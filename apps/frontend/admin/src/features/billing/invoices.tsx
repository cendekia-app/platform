import { listConsoleInvoices, type InvoiceSummary } from "@cendekia/api-client/billing";
import { formatDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import {
  SubscriptionInvoiceBadge,
  subscriptionInvoiceStates,
} from "@cendekia/ui/components/subscription-invoice";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { invoiceMonths } from "@cendekia/ui/lib/subscription-invoice";
import { PlusIcon } from "@heroicons/react/20/solid";
import { useState } from "react";

import { RecordList } from "~/components/record-list";
import { TwoLine } from "~/components/two-line";
import { ok, readOptions } from "~/lib/console-api";
import { usePages } from "~/lib/use-pages";

import { InvoiceSheet } from "./invoice-sheet";
import { IssueInvoice } from "./issue-invoice";

type State = InvoiceSummary["state"];
type Filter = "all" | State;
const filters: Filter[] = ["all", "overdue", "open", "partial", "paid", "cancelled"];

/** What Cendekia has billed its foundations and what is still to come in (spec 0051 UX-001). */
export function ConsoleInvoices() {
  const [filter, setFilter] = useState<Filter>("all");
  const [open, setOpen] = useState<string>();
  const [making, setMaking] = useState(false);
  const pages = usePages<InvoiceSummary>(["billing", "invoices", filter], (cursor) =>
    ok(listConsoleInvoices({ state: filter === "all" ? undefined : filter, cursor }, readOptions)),
  );
  const make = (
    <Button variant="primary" onClick={() => setMaking(true)}>
      <PlusIcon aria-hidden />
      {m.sub_inv_make()}
    </Button>
  );
  return (
    <Page>
      <PageHeader title={m.sub_inv_console()} actions={make} />
      <Block>
        <RecordList<InvoiceSummary>
          toolbar={
            <Toolbar
              inset
              status={{
                label: m.sub_inv_status(),
                value: filter,
                onChange: setFilter,
                options: filters.map((value) => ({
                  value,
                  label:
                    value === "all" ? m.sub_inv_all() : subscriptionInvoiceStates[value].label(),
                })),
              }}
            />
          }
          pages={pages}
          columns={[
            { label: m.console_foundation(), main: true },
            { label: m.sub_inv_months(), width: "w-52", hide: "@3xl" },
            { label: m.sub_inv_due(), width: "w-32", hide: "@2xl" },
            { label: m.sub_inv_status(), width: "w-36", hide: "@xl" },
            { label: m.sub_inv_total(), width: "w-32", align: "right", strong: true },
          ]}
          row={(invoice) => ({
            key: invoice.id,
            onClick: () => setOpen(invoice.id),
            cells: [
              <TwoLine
                key="name"
                title={invoice.foundationName}
                note={
                  <>
                    <span className="hidden @xl:inline">{invoice.number}</span>
                    <span className="@xl:hidden">
                      {subscriptionInvoiceStates[invoice.state].label()}
                    </span>
                  </>
                }
              />,
              invoiceMonths(invoice),
              formatDate(new Date(invoice.dueOn), { month: "short" }),
              <SubscriptionInvoiceBadge key="state" state={invoice.state} />,
              formatRupiah(invoice.total),
            ],
          })}
          empty={{
            title: filter === "all" ? m.sub_inv_none() : m.console_no_match(),
            description: filter === "all" ? m.sub_inv_none_console() : m.console_no_match_next(),
          }}
        />
      </Block>
      {open && <InvoiceSheet id={open} onClose={() => setOpen(undefined)} />}
      {making && <IssueInvoice onClose={() => setMaking(false)} />}
    </Page>
  );
}

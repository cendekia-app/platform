import type { InvoiceSummary } from "@cendekia/api-client/billing";

const settled = (invoice: InvoiceSummary) =>
  invoice.state === "paid" || invoice.state === "cancelled";

/** What still has to be paid, the earliest due day first, apart from what is done. */
export function splitInvoices(invoices: readonly InvoiceSummary[]) {
  return {
    due: invoices
      .filter((invoice) => !settled(invoice))
      .toSorted((a, b) => a.dueOn.localeCompare(b.dueOn)),
    done: invoices.filter(settled),
  };
}

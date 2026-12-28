import type { Invoice } from "@cendekia/api-client/billing";
import { formatDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { subscriptionInvoiceStates } from "@cendekia/ui/components/subscription-invoice";
import { invoiceGroups, invoiceMonths } from "@cendekia/ui/lib/subscription-invoice";
import { Fragment } from "react";

import { Letterhead, Paper } from "~/components/documents/paper";

const cell = "border doc-rule px-2 py-1 align-top";
const day = (on: string) => formatDate(new Date(on));

/** The invoice on A4 for the foundation's own books. Cendekia is the sender, so its name heads the sheet. */
export function InvoicePaper({ invoice }: { invoice: Invoice }) {
  const facts = [
    [m.sub_inv_number(), invoice.number],
    [m.sub_inv_for(), invoice.foundationName],
    [m.sub_inv_agreement(), invoice.reference],
    [m.sub_inv_months(), invoiceMonths(invoice)],
    [m.sub_inv_issued(), day(invoice.issuedOn)],
    [m.sub_inv_due(), day(invoice.dueOn)],
    [m.sub_inv_status(), subscriptionInvoiceStates[invoice.state].label()],
  ];
  const sums: [string, number][] = [
    [m.sub_inv_total(), invoice.total],
    [m.sub_inv_received(), invoice.paid],
    [m.sub_inv_left(), invoice.state === "cancelled" ? 0 : invoice.total - invoice.paid],
  ];
  return (
    <Paper>
      <Letterhead name="Cendekia" number="" address="" />
      <h2 className="doc-text-title mt-4 text-center uppercase">{m.sub_inv_paper()}</h2>
      <dl className="mt-3 flex flex-col gap-0.5">
        {facts.map(([name, value]) => (
          <div key={name} className="flex gap-2">
            <dt className="w-40 shrink-0">{name}</dt>
            <dd>: {value}</dd>
          </div>
        ))}
      </dl>
      <table className="mt-4 w-full border-collapse">
        <thead>
          <tr className="text-left">
            <th className={cell}>{m.sub_inv_lines()}</th>
            <th className={`${cell} w-40 text-right`}>{m.sub_inv_total()}</th>
          </tr>
        </thead>
        <tbody>
          {invoiceGroups(invoice.lines).map((group) => (
            <Fragment key={group.key}>
              {group.name && (
                <tr className="break-inside-avoid font-bold">
                  <td className={cell}>{group.name}</td>
                  <td className={`${cell} text-right`}>{formatRupiah(group.amount)}</td>
                </tr>
              )}
              {group.lines.map(({ key, title, note, amount }) => (
                <tr key={key} className="break-inside-avoid">
                  <td className={cell}>
                    {title}
                    <br />
                    <span className="doc-text-small">{note}</span>
                  </td>
                  <td className={`${cell} text-right`}>{formatRupiah(amount)}</td>
                </tr>
              ))}
            </Fragment>
          ))}
          {sums.map(([name, amount]) => (
            <tr key={name} className="break-inside-avoid font-bold">
              <td className={`${cell} text-right`}>{name}</td>
              <td className={`${cell} text-right`}>{formatRupiah(amount)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </Paper>
  );
}

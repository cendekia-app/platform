import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

import { invoiceGroups, type SubscriptionLine } from "../lib/subscription-invoice";
import { Badge, type BadgeTone } from "./badge";

export type SubscriptionInvoiceState = "open" | "partial" | "overdue" | "paid" | "cancelled";

/** How far an invoice from Cendekia is paid, in the words the console and the school share. */
export const subscriptionInvoiceStates: Record<
  SubscriptionInvoiceState,
  { label: () => string; tone: BadgeTone }
> = {
  open: { label: m.sub_inv_open, tone: "info" },
  partial: { label: m.sub_inv_partial, tone: "warning" },
  overdue: { label: m.sub_inv_overdue, tone: "danger" },
  paid: { label: m.sub_inv_paid, tone: "success" },
  cancelled: { label: m.sub_inv_cancelled, tone: "neutral" },
};

export function SubscriptionInvoiceBadge({ state }: { state: SubscriptionInvoiceState }) {
  const { label, tone } = subscriptionInvoiceStates[state];
  return <Badge tone={tone}>{label()}</Badge>;
}

/** What an invoice charges, per school and month with its calculation, and the total. */
export function SubscriptionInvoiceLines({
  lines,
  total,
}: {
  lines: readonly SubscriptionLine[];
  total: number;
}) {
  return (
    <div className="flex flex-col gap-5 text-sm">
      {invoiceGroups(lines).map((group) => (
        <div key={group.key}>
          {group.name && (
            <h4 className="flex items-baseline justify-between gap-4 border-b pb-2 font-semibold">
              <span className="min-w-0 wrap-anywhere">{group.name}</span>
              <span className="shrink-0 tabular">{formatRupiah(group.amount)}</span>
            </h4>
          )}
          <ul className="divide-y divide-border/70">
            {group.lines.map(({ key, title, note, amount }) => (
              <li key={key} className="flex items-start justify-between gap-4 py-2.5">
                <span className="grid min-w-0 gap-0.5">
                  <span>{title}</span>
                  <span className="text-xs text-muted-foreground tabular">{note}</span>
                </span>
                <span className="shrink-0 tabular">{formatRupiah(amount)}</span>
              </li>
            ))}
          </ul>
        </div>
      ))}
      <p className="flex items-baseline justify-between gap-4 border-t pt-3 font-semibold">
        <span>{m.sub_inv_total()}</span>
        <span className="text-base tabular">{formatRupiah(total)}</span>
      </p>
    </div>
  );
}

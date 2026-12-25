import type { FeeInvoice } from "@cendekia/api-client/finance";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";

import { invoiceStates } from "../model/words";

/** How late a bill is while money is still owed, otherwise how far it is paid. */
export function InvoiceBadge({ bill }: { bill: FeeInvoice }) {
  if (bill.overdueDays > 0 && bill.balance > 0)
    return <Badge tone="warning">{m.fee_days_late({ days: bill.overdueDays })}</Badge>;
  const state = invoiceStates[bill.status];
  return <Badge tone={state.tone}>{state.label()}</Badge>;
}

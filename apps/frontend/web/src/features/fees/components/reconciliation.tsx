import type { FeeAging } from "@cendekia/api-client/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Notice } from "@cendekia/ui/components/notice";

import { dayText } from "../model/periods";

/** Speaks up when the bills and the ledger do not agree; otherwise says how far the nightly check got. */
export function Reconciliation({
  state,
  difference,
  through,
}: {
  state: FeeAging["reconciliation"];
  difference?: number;
  through?: string;
}) {
  if (state === "matched") return null;
  if (state === "pending" && through)
    return (
      <p className="text-sm text-muted-foreground">
        {m.fee_reconcile_through({ date: dayText(through) })}
      </p>
    );
  if (state === "pending") return <Notice title={m.fee_reconcile_pending()} />;
  return (
    <Notice
      tone="danger"
      title={
        difference
          ? m.fee_reconcile_off_by({ amount: formatRupiah(Math.abs(difference)) })
          : m.fee_reconcile_off()
      }
    />
  );
}

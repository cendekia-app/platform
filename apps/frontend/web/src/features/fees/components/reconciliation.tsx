import type { FeeAging } from "@cendekia/api-client/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Notice } from "@cendekia/ui/components/notice";

/** Speaks up only when the bills and the ledger do not agree, or nobody has compared them yet. */
export function Reconciliation({
  state,
  difference,
}: {
  state: FeeAging["reconciliation"];
  difference?: number;
}) {
  if (state === "matched") return null;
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

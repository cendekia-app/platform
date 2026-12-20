import type { CollectiveDeposit } from "@cendekia/api-client/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Link } from "@tanstack/react-router";

import { sumRupiah } from "~/lib/rupiah";

/**
 * What the server recorded, from the response of the deposit: one receipt number per student, the total, and the
 * next step for the money, which goes to the treasurer.
 */
export function DepositReceipt({
  deposit,
  onDismiss,
}: {
  deposit: CollectiveDeposit;
  onDismiss: () => void;
}) {
  // The total is added exactly from the recorded lines; the server's own total is the fallback without lines.
  const total = deposit.lines?.length
    ? sumRupiah(deposit.lines.map((l) => l.amount))
    : deposit.total;
  return (
    <section
      aria-labelledby="deposit-receipt"
      className="flex flex-col gap-4 rounded-lg border border-border p-4"
    >
      <div aria-live="polite" className="flex flex-col gap-1">
        <h3 id="deposit-receipt" className="text-base font-semibold">
          {m.deposit_receipt_title()}
        </h3>
        <p className="text-sm text-muted-foreground">
          {m.deposit_receipt_total()}{" "}
          <strong className="text-foreground tabular">{formatRupiah(total)}</strong>
        </p>
      </div>
      {deposit.lines && (
        <ul className="flex flex-col gap-1 text-sm">
          {deposit.lines.map((line) => (
            <li key={line.depositLineId} className="flex justify-between gap-3">
              <span className="text-muted-foreground">
                {m.deposit_receipt_number({ number: line.receiptNumber })}
              </span>
              <span className="tabular">{formatRupiah(line.amount)}</span>
            </li>
          ))}
        </ul>
      )}
      <div className="flex flex-col gap-1 rounded-lg bg-subtle p-3 text-sm">
        <strong>{m.deposit_next_step()}</strong>
        <span className="text-muted-foreground">{m.deposit_next_step_detail()}</span>
      </div>
      <div className="flex flex-wrap gap-2">
        <Button variant="primary" asChild>
          <Link to="/savings/handovers" search={true}>
            {m.deposit_next_step()}
          </Link>
        </Button>
        <Button variant="ghost" onClick={onDismiss}>
          {m.deposit_another()}
        </Button>
      </div>
    </section>
  );
}

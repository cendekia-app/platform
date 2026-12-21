import { type CollectiveDeposit, getDepositReceipts } from "@cendekia/api-client/finance";
import { formatDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { useMutation } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";

import { sumRupiah } from "~/lib/rupiah";

import {
  depositCode,
  type ReceiptIdentity,
  receiptProblemOf,
  studentName,
} from "../model/deposit-receipt";

/** The posting date as the server recorded it (a calendar day), read without a time zone shift. */
function postedDate(postedOn: string | undefined): string | null {
  const day = /^(\d{4})-(\d{2})-(\d{2})$/.exec(postedOn ?? "");
  if (!day) return null;
  // Noon in Jakarta (05:00 UTC) is the same calendar day there, whatever the device's zone.
  return formatDate(new Date(Date.UTC(+day[1]!, +day[2]! - 1, +day[3]!, 5)));
}

/**
 * Fetches the receipts PDF of the deposit and hands it to the device: the share sheet where it can share files, else
 * the PDF in a new tab, where the viewer prints it. A person who closes the share sheet is not told of an error.
 */
async function shareReceipts(deposit: CollectiveDeposit) {
  const { data } = await getDepositReceipts(deposit.id);
  // apiFetch throws for any refusal, so a PDF answer is always a Blob.
  if (!(data instanceof Blob)) throw new Error("receipts: unexpected answer");
  const code = depositCode(deposit);
  const file = new File([data], `struk-${code}.pdf`, { type: "application/pdf" });
  if (navigator.canShare?.({ files: [file] })) {
    try {
      await navigator.share({ files: [file], title: m.deposit_receipt_share_title({ code }) });
    } catch (error) {
      if (!(error instanceof DOMException && error.name === "AbortError")) throw error;
    }
    return;
  }
  const url = URL.createObjectURL(data);
  window.open(url, "_blank", "noopener");
  setTimeout(() => URL.revokeObjectURL(url), 60_000);
}

/**
 * What the server recorded, from the response of the deposit: one receipt number per student, the total, and the
 * next step for the money, which goes to the treasurer.
 */
export function DepositReceipt({
  deposit,
  identity,
  onDismiss,
}: {
  deposit: CollectiveDeposit;
  /** The class and student names read when the deposit was sent. */
  identity: ReceiptIdentity;
  onDismiss: () => void;
}) {
  const print = useMutation({ mutationFn: () => shareReceipts(deposit) });
  const date = postedDate(deposit.postedOn);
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
      <dl className="grid grid-cols-[auto_1fr] gap-x-3 gap-y-1 text-sm">
        <dt className="text-muted-foreground">{m.deposit_receipt_class()}</dt>
        <dd>{identity.className ?? m.deposit_receipt_class_none()}</dd>
        {date && (
          <>
            <dt className="text-muted-foreground">{m.deposit_receipt_date()}</dt>
            <dd>{date}</dd>
          </>
        )}
        <dt className="text-muted-foreground">{m.deposit_receipt_code()}</dt>
        <dd className="tabular">{depositCode(deposit)}</dd>
      </dl>
      {deposit.lines && (
        <ul className="flex flex-col gap-1 text-sm">
          {deposit.lines.map((line) => (
            <li key={line.depositLineId} className="flex justify-between gap-3">
              <span className="flex min-w-0 flex-col">
                <span className="wrap-anywhere">{studentName(identity, line.accountId)}</span>
                <span className="text-muted-foreground">
                  {m.deposit_receipt_number({ number: line.receiptNumber })}
                </span>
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
      {print.isError && (
        <p role="alert" className="text-sm text-destructive-ink">
          {receiptProblemOf(print.error)}
        </p>
      )}
      <div className="flex flex-wrap gap-2">
        <Button variant="secondary" disabled={print.isPending} onClick={() => print.mutate()}>
          {print.isPending ? m.deposit_receipt_printing() : m.deposit_receipt_print()}
        </Button>
        <Button variant="secondary" asChild>
          <Link to="/class-savings/history" search={true}>
            {m.nav_class_ledger()}
          </Link>
        </Button>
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

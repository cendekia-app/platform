import type { FeeReceipt } from "@cendekia/api-client/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";

import { Facts, type Fact } from "~/components/display/fact-list";

import { dayText } from "../model/periods";
import { channels, receiptKinds } from "../model/words";

/** The receipt as it is printed, so a screen reader and a phone get the same words as the paper. */
export function ReceiptView({ receipt }: { receipt: FeeReceipt }) {
  const facts: Fact[] = [
    { label: m.fee_receipt_number(), value: receipt.number },
    { label: m.fee_receipt_date(), value: dayText(receipt.receivedOn ?? receipt.issuedOn) },
    ...(receipt.studentDisplay ? [{ label: m.fee_student(), value: receipt.studentDisplay }] : []),
    ...(receipt.classGroupName
      ? [{ label: m.fee_receipt_class(), value: receipt.classGroupName }]
      : []),
    ...(receipt.schoolYearLabel ? [{ label: m.fee_year(), value: receipt.schoolYearLabel }] : []),
    ...(receipt.channel ? [{ label: m.fee_channel(), value: channels[receipt.channel]() }] : []),
    { label: m.fee_receipt_by(), value: receipt.issuedBy },
  ];
  return (
    <article className="flex flex-col gap-4 rounded-xl border p-4 sm:p-5">
      <header className="flex flex-col gap-0.5 border-b pb-4">
        <span className="font-semibold">{receipt.unitName}</span>
        {receipt.unitAddress && (
          <span className="text-sm text-muted-foreground">{receipt.unitAddress}</span>
        )}
      </header>
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h3 className="text-sm font-semibold">{receiptKinds[receipt.kind]()}</h3>
        {receipt.reversed && <Badge tone="danger">{m.fee_receipt_reversed()}</Badge>}
      </div>
      <Facts items={facts} className="-my-2" />
      <ul className="flex flex-col gap-3 border-y py-4 text-sm">
        {receipt.lines.map((line, index) => (
          <li
            key={line.invoiceId ?? String(index)}
            className="flex items-start justify-between gap-4"
          >
            <span className="flex min-w-0 flex-col gap-0.5">
              <span className="wrap-anywhere">{line.description}</span>
              {line.statusAfter && (
                <span className="text-xs text-muted-foreground">
                  {line.statusAfter === "paid"
                    ? m.fee_settled()
                    : m.fee_receipt_left({ amount: formatRupiah(line.remainingBalanceAfter ?? 0) })}
                </span>
              )}
            </span>
            <span className="shrink-0 font-medium tabular">{formatRupiah(line.amount)}</span>
          </li>
        ))}
      </ul>
      <div className="flex flex-col gap-1">
        <span className="flex items-baseline justify-between gap-4">
          <span className="text-sm text-muted-foreground">{m.fee_amount()}</span>
          <strong className="text-xl font-semibold tabular">{formatRupiah(receipt.amount)}</strong>
        </span>
        <span className="text-sm">
          <span className="text-muted-foreground">{m.fee_receipt_words()}: </span>
          <span className="wrap-anywhere">{receipt.amountInWords}</span>
        </span>
      </div>
      {receipt.stampReviewRequired && (
        <p className="text-sm text-warning-ink">{m.fee_receipt_stamp()}</p>
      )}
    </article>
  );
}

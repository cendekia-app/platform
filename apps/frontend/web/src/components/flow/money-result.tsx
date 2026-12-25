import { formatRupiah } from "@cendekia/i18n";
import type { ReactNode } from "react";

/** The full result after money moves: the amount, its receipt number, who acts next and the next action. */
export function MoneyResult({
  title,
  who,
  amount,
  receiptLabel,
  receiptNumber,
  next,
  actions,
}: {
  title: string;
  who: string;
  amount: number;
  receiptLabel: string;
  receiptNumber: string | null;
  next: string;
  actions: ReactNode;
}) {
  return (
    <output className="flex flex-col items-center gap-2 py-4 text-center">
      <p className="text-sm font-medium text-muted-foreground">{title}</p>
      <p className="text-3xl font-semibold tabular">{formatRupiah(amount)}</p>
      <p className="text-sm font-medium">{who}</p>
      {receiptNumber && (
        <p className="text-sm text-muted-foreground">
          {receiptLabel}{" "}
          <span className="font-semibold text-foreground tabular">{receiptNumber}</span>
        </p>
      )}
      <p className="mt-2 max-w-prose text-sm text-muted-foreground">{next}</p>
      <div className="mt-4 flex w-full flex-col gap-2">{actions}</div>
    </output>
  );
}

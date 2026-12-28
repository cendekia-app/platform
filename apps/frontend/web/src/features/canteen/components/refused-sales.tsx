import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { WarningCircleIcon } from "@phosphor-icons/react";
import { useState } from "react";

import { AskDialog } from "~/components/forms/ask-dialog";
import { momentText } from "~/lib/day-text";

import type { WaitingSale } from "../model/waiting-sale";

/** Purchases the school refused after the connection came back. They stay until the cashier dealt with them (UX-003). */
export function RefusedSales({
  sales,
  onRetry,
  onForget,
}: {
  sales: readonly WaitingSale[];
  onRetry: (sale: WaitingSale) => void;
  onForget: (sale: WaitingSale) => void;
}) {
  const [asked, ask] = useState<WaitingSale>();
  if (sales.length === 0) return null;
  return (
    <Card>
      <CardHeader
        icon={<WarningCircleIcon />}
        title={m.cnt_refused_sales()}
        description={m.cnt_refused_sales_about()}
      />
      <ul className="divide-y px-5 pb-2">
        {sales.map((sale) => (
          <li
            key={sale.key}
            className="flex flex-col gap-3 py-3 text-sm sm:flex-row sm:items-center sm:justify-between"
          >
            <span className="min-w-0">
              <span className="block font-medium wrap-anywhere">
                {sale.buyer.name}, {formatRupiah(sale.total)}
              </span>
              <span className="block text-destructive-ink">{sale.refused}</span>
              <span className="block text-muted-foreground">{momentText(sale.soldAt)}</span>
            </span>
            <span className="flex shrink-0 gap-2">
              <Button className="flex-1 pointer-coarse:min-h-11" onClick={() => ask(sale)}>
                {m.cnt_refused_forget()}
              </Button>
              <Button className="flex-1 pointer-coarse:min-h-11" onClick={() => onRetry(sale)}>
                {m.cnt_refused_retry()}
              </Button>
            </span>
          </li>
        ))}
      </ul>
      {asked && (
        <AskDialog
          title={m.cnt_forget_ask({ name: asked.buyer.name })}
          about={m.cnt_forget_about({ amount: formatRupiah(asked.total) })}
          action={m.cnt_refused_forget()}
          send={() => Promise.resolve(onForget(asked))}
          onDone={() => ask(undefined)}
          onClose={() => ask(undefined)}
        />
      )}
    </Card>
  );
}

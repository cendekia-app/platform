import type { StallSaleRecord } from "@cendekia/api-client/canteen";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardFooter, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { ReceiptIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { AskDialog } from "~/components/forms/ask-dialog";
import { boughtText } from "~/lib/pocket-money";
import { sumRupiah } from "~/lib/rupiah";

import { canteenApi, keys } from "../hooks/canteen-api";
import { MovementRow } from "./movement-row";

const shownAtOnce = 30;

/** What a stall sold in the last 90 days. A purchase of today can be taken back (0070 FR-012). */
export function SalesCard({
  unit,
  stall,
  canRefund = false,
}: {
  unit: string;
  stall: string;
  canRefund?: boolean;
}) {
  const client = useQueryClient();
  const [shown, show] = useState(shownAtOnce);
  const [asked, ask] = useState<StallSaleRecord>();
  const query = useQuery({
    queryKey: keys.sales(unit, stall),
    queryFn: () => canteenApi.sales(unit, stall),
  });
  const soldToday = query.data?.items.filter(
    ({ kind, day, returned }) => kind === "sale" && day === query.data.today && !returned,
  );
  return (
    <Card>
      <CardHeader
        icon={<ReceiptIcon />}
        title={m.cnt_sold()}
        description={
          soldToday &&
          m.cnt_sold_today({ amount: formatRupiah(sumRupiah(soldToday.map((one) => one.amount))) })
        }
      />
      <ListState
        query={query}
        explain={errorMessage}
        empty={query.data?.items.length === 0 && <EmptyState title={m.cnt_sold_none()} />}
      >
        {({ items }) => (
          <>
            <ul className="divide-y px-5 pb-2">
              {items.slice(0, shown).map((sale) => (
                <SaleRow
                  key={sale.id}
                  sale={sale}
                  onRefund={canRefund && sale.refundable ? () => ask(sale) : undefined}
                />
              ))}
            </ul>
            {items.length > shown && (
              <CardFooter>
                <Button
                  className="pointer-coarse:min-h-11"
                  onClick={() => show((before) => before + shownAtOnce)}
                >
                  {m.deposit_more()}
                </Button>
              </CardFooter>
            )}
          </>
        )}
      </ListState>
      {asked && (
        <AskDialog
          title={m.cnt_refund_ask({ amount: formatRupiah(asked.amount) })}
          about={m.cnt_refund_about({ name: asked.studentName, what: boughtText(asked.lines) })}
          action={m.cnt_refund()}
          send={() => canteenApi.refund(unit, asked.id)}
          onDone={() => {
            void client.invalidateQueries({ queryKey: keys.all(unit) });
            toast.success(m.cnt_refunded());
            ask(undefined);
          }}
          onClose={() => ask(undefined)}
        />
      )}
    </Card>
  );
}

function SaleRow({ sale, onRefund }: { sale: StallSaleRecord; onRefund?: () => void }) {
  return (
    <MovementRow
      movement={{ ...sale, stallName: "", correctable: false }}
      about={sale.studentName}
      amount={formatRupiah(sale.amount)}
      action={
        onRefund && (
          <Button size="sm" className="pointer-coarse:min-h-11" onClick={onRefund}>
            {m.cnt_refund()}
          </Button>
        )
      }
    />
  );
}

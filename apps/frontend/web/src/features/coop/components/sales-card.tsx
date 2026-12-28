import type { CoopSale } from "@cendekia/api-client/coop";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardFooter, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { ReceiptIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { RecordRow } from "~/components/display/record-row";
import { momentText } from "~/lib/day-text";

import { coopApi, keys } from "../hooks/coop-api";
import { goodsText, movementNames } from "../model/words";
import { ReturnDialog } from "./return-dialog";

const shownAtOnce = 30;

/** What was sold and came back in the last 90 days. */
export function SalesCard({
  unit,
  canReturn = false,
  onSaved,
}: {
  unit: string;
  canReturn?: boolean;
  onSaved: (text: string) => void;
}) {
  const query = useQuery({ queryKey: keys.sales(unit), queryFn: () => coopApi.sales(unit) });
  const [shown, show] = useState(shownAtOnce);
  const [asked, ask] = useState<CoopSale>();
  return (
    <Card>
      <CardHeader icon={<ReceiptIcon />} title={m.cnt_sold()} />
      <ListState
        query={query}
        explain={errorMessage}
        empty={query.data?.items.length === 0 && <EmptyState title={m.cnt_sold_none()} />}
      >
        {({ items }) => (
          <>
            <ul className="divide-y px-5 pb-2">
              {items.slice(0, shown).map((sale) => (
                <RecordRow
                  key={sale.id}
                  title={movementNames[sale.kind]()}
                  about={[sale.buyerName, goodsText(sale.lines)].filter(Boolean).join(". ")}
                  when={m.cnt_when_who({ when: momentText(sale.recordedAt), name: sale.staffName })}
                  amount={formatRupiah(sale.amount)}
                  action={
                    canReturn &&
                    sale.lines.some(({ left }) => left > 0) && (
                      <Button
                        size="sm"
                        className="pointer-coarse:min-h-11"
                        onClick={() => ask(sale)}
                      >
                        {m.cps_return()}
                      </Button>
                    )
                  }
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
        <ReturnDialog
          unit={unit}
          sale={asked}
          onSaved={(text) => {
            onSaved(text);
            ask(undefined);
          }}
          onClose={() => ask(undefined)}
        />
      )}
    </Card>
  );
}

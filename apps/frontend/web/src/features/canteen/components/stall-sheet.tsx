import type { CanteenStall } from "@cendekia/api-client/canteen";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";

import { Facts } from "~/components/display/fact-list";

import { SalesCard } from "./sales-card";
import type { StallAccess } from "./stalls-page";

/** One stall: who sells there, its menu, what the school owes it and what it sold. */
export function StallSheet({
  unit,
  stall,
  can,
  onAsk,
  onClose,
}: {
  unit: string;
  stall: CanteenStall;
  can: StallAccess;
  onAsk: (form: "stall" | "menu" | "pay") => void;
  onClose: () => void;
}) {
  const { name, outside, cashiers, menu, owed } = stall;
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent width="lg">
        <SheetHeader>
          <SheetTitle className="wrap-anywhere">{name}</SheetTitle>
          <SheetDescription>
            {outside ? m.cnt_stall_outside() : m.cnt_stall_school()}
          </SheetDescription>
        </SheetHeader>
        <SheetBody className="flex flex-col gap-6">
          <Facts
            items={[
              { label: m.cnt_owed_one(), value: formatRupiah(owed), strong: true },
              {
                label: m.cnt_cashiers(),
                value: cashiers.map((one) => one.name).join(", ") || m.cnt_cashiers_none(),
              },
            ]}
          />
          <section aria-label={m.cnt_menu()}>
            <div className="flex items-center justify-between gap-3">
              <h3 className="font-medium">{m.cnt_menu()}</h3>
              {can.menu && (
                <Button className="pointer-coarse:min-h-11" onClick={() => onAsk("menu")}>
                  {m.cnt_menu_change()}
                </Button>
              )}
            </div>
            {menu.length === 0 ? (
              <p className="mt-1 text-sm text-muted-foreground">{m.cnt_menu_none()}</p>
            ) : (
              <ul className="mt-1 divide-y text-sm">
                {menu.map((item) => (
                  <li key={item.id} className="flex items-center justify-between gap-3 py-2.5">
                    <span className="flex min-w-0 flex-wrap items-center gap-2 wrap-anywhere">
                      {item.name}
                      {item.learning && <Badge tone="info">{m.pkt_learning()}</Badge>}
                    </span>
                    <span className="shrink-0 font-medium tabular">{formatRupiah(item.price)}</span>
                  </li>
                ))}
              </ul>
            )}
          </section>
          {can.sales && <SalesCard unit={unit} stall={stall.id} />}
        </SheetBody>
        {(can.manage || can.pay) && (
          <SheetFooter>
            {can.manage && (
              <Button className="min-h-11" onClick={() => onAsk("stall")}>
                {m.cnt_stall_change()}
              </Button>
            )}
            {can.pay && owed > 0 && (
              <Button
                variant="primary"
                className="min-h-11 sm:ml-auto"
                onClick={() => onAsk("pay")}
              >
                {m.cnt_pay()}
              </Button>
            )}
          </SheetFooter>
        )}
      </SheetContent>
    </Sheet>
  );
}

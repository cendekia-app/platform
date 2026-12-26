import type { CanteenStall, StallBuyer } from "@cendekia/api-client/canteen";
import { formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Notice } from "@cendekia/ui/components/notice";
import { useRef, useState } from "react";

import { TillLayout, TillOrder } from "~/components/desk/till-layout";

import { type Sold, useTill } from "../hooks/use-till";
import { type Cart, countOf, emptyCart, sumsOf, withQuantity } from "../model/cart";
import { leftFor } from "../model/waiting-sale";
import { MenuTiles } from "./menu-tiles";
import { OrderBuyer } from "./order-buyer";
import { OrderLines, OrderTotal, Receipt } from "./order-parts";
import { OtherAmountDialog } from "./other-amount-dialog";
import { RefusedSales } from "./refused-sales";

/** Menu first, then the pupil, then one press (0070 UX-002). It goes on without a connection. */
export function Till({
  unit,
  account,
  stall,
  onMenu,
}: {
  unit: string;
  account: string;
  stall: CanteenStall;
  onMenu: () => void;
}) {
  const till = useTill(unit, stall, account);
  const [cart, setCart] = useState<Cart>(emptyCart);
  const [buyer, serve] = useState<StallBuyer>();
  const [sold, setSold] = useState<Sold>();
  const [open, setOpen] = useState(false);
  const [typing, type] = useState(false);
  const finder = useRef<Pick<HTMLInputElement, "focus">>(null);
  const { total, counted } = sumsOf(stall.menu, cart);
  const count = countOf(stall.menu, cart);
  const left = buyer && leftFor(buyer, till.waiting);
  // A USB card reader types into the field that has the cursor; on a phone it would open the keyboard.
  const awaitCard = () => {
    if (window.matchMedia("(pointer: fine)").matches) finder.current?.focus();
  };

  const change = (next: Cart) => {
    setSold(undefined);
    till.clearRefusal();
    setCart(next);
  };
  const pick = (next: StallBuyer | undefined) => {
    till.clearRefusal();
    serve(next);
  };
  async function sell() {
    if (!buyer || total === 0 || till.busy) return;
    const done = await till.sell(buyer, cart);
    if (!done) return;
    setSold(done);
    setCart(emptyCart);
    serve(undefined);
    setOpen(false);
    window.setTimeout(awaitCard);
  }
  const receipt = sold && <Receipt sold={sold} left={leftFor(sold.buyer, till.waiting)} />;
  const order = (
    <TillOrder
      buyer={<OrderBuyer {...{ unit, till, buyer, finder }} stall={stall.id} onPick={pick} />}
      total={
        <OrderTotal
          total={total}
          refusal={till.refusal}
          tooMuch={!!buyer && till.offline && counted > (left ?? 0)}
          ready={!!buyer && total > 0}
          busy={till.busy}
          onSell={() => void sell()}
        />
      }
    >
      {total > 0 ? (
        <OrderLines menu={stall.menu} cart={cart} onChange={change} />
      ) : (
        (receipt ?? <p className="text-sm text-muted-foreground">{m.cnt_order_empty()}</p>)
      )}
    </TillOrder>
  );
  return (
    <div className="flex flex-1 flex-col gap-3">
      {(till.offline || till.queued > 0) && (
        <Notice
          tone="warning"
          title={
            till.queued > 0 ? m.cnt_waiting({ count: formatNumber(till.queued) }) : m.cnt_offline()
          }
        >
          {till.offline ? m.cnt_offline_about() : m.cnt_waiting_about()}
        </Notice>
      )}
      <RefusedSales
        sales={till.waiting.filter(({ refused }) => refused)}
        onRetry={till.retry}
        onForget={till.forget}
      />
      <TillLayout
        title={m.cnt_order()}
        about={m.cnt_order_about()}
        open={open}
        onOpenChange={setOpen}
        order={order}
        goods={
          <>
            {stall.menu.length === 0 && (
              <EmptyState
                title={m.cnt_menu_none()}
                description={m.cnt_menu_none_hint()}
                action={<Button onClick={onMenu}>{m.cnt_menu_change()}</Button>}
              />
            )}
            <MenuTiles
              menu={stall.menu}
              cart={cart}
              onAdd={(id) => {
                change(withQuantity(cart, id, (cart.picks[id] ?? 0) + 1));
                awaitCard();
              }}
              onOther={() => type(true)}
            />
          </>
        }
        bar={
          total > 0 ? (
            <Button
              variant="primary"
              className="min-h-12 justify-between text-base"
              onClick={() => setOpen(true)}
            >
              <span>{m.cnt_order_count({ count: formatNumber(count) })}</span>
              <span className="tabular">{formatRupiah(total)}</span>
            </Button>
          ) : (
            receipt
          )
        }
      />
      {typing && (
        <OtherAmountDialog
          amount={cart.other}
          onSaved={(other) => {
            change({ ...cart, other });
            type(false);
          }}
          onClose={() => type(false)}
        />
      )}
    </div>
  );
}

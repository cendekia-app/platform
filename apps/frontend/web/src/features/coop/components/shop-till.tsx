import type { CoopOrder, CoopPerson, CoopProduct, CoopSaleForm } from "@cendekia/api-client/coop";
import { formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { useState } from "react";

import { TillLayout, TillOrder } from "~/components/desk/till-layout";
import { useCommand } from "~/components/forms/use-command";

import { coopApi } from "../hooks/coop-api";
import {
  type Basket,
  basketOf,
  countOf,
  emptyBasket,
  goodsOf,
  linesOf,
  totalOf,
  withPieces,
} from "../model/order";
import { ProductTiles } from "./product-tiles";
import { BasketLines, Buyer, BasketTotal } from "./shop-parts";

/** The till of the shop, laid out as the canteen's (0071 UX-002). An order fills it with what a guardian asked for. */
export function ShopTill({
  unit,
  products,
  people,
  order,
  onSold,
  onLeave,
}: {
  unit: string;
  products: readonly CoopProduct[];
  people: readonly CoopPerson[];
  order?: CoopOrder;
  onSold: () => void;
  /** The order stays open and is not served now. */
  onLeave: () => void;
}) {
  const [basket, setBasket] = useState<Basket>(order ? basketOf(order) : emptyBasket);
  const [buyer, serve] = useState(
    order && people.find(({ studentId }) => studentId === order.studentId),
  );
  const [via, setVia] = useState<CoopSaleForm["via"]>("cash");
  const [open, setOpen] = useState(!!order);
  const goods = goodsOf(products);
  const lines = linesOf(goods, basket);
  const total = totalOf(goods, basket);
  const command = useCommand<void, unknown>({
    send: (key) =>
      coopApi.sell(unit, key, {
        via,
        total,
        items: lines.map(({ goods: { id }, quantity }) => ({ variantId: id, quantity })),
        ...(buyer?.studentId ? { studentId: buyer.studentId } : { memberId: buyer?.memberId }),
        ...(basket.order ? { orderId: basket.order } : {}),
      }),
    done: () => {
      setBasket(emptyBasket);
      serve(undefined);
      setOpen(false);
      onSold();
    },
  });
  const change = (next: Basket) => {
    command.changed();
    setBasket(next);
  };
  const clear = () => {
    change(emptyBasket);
    if (basket.order) {
      serve(undefined);
      onLeave();
    }
  };
  return (
    <TillLayout
      title={basket.order ? m.cps_order_served() : m.cnt_order()}
      about={m.cps_order_about()}
      open={open}
      onOpenChange={setOpen}
      goods={
        products.length === 0 ? (
          <EmptyState title={m.cps_products_none()} description={m.cps_products_none_hint()} />
        ) : (
          <ProductTiles
            products={products}
            pieces={basket.pieces}
            onAdd={(id) => {
              const one = goods.find((some) => some.id === id);
              if (one) change(withPieces(basket, one, (basket.pieces[id] ?? 0) + 1));
            }}
          />
        )
      }
      order={
        <TillOrder
          buyer={
            <Buyer
              people={people}
              buyer={buyer}
              fixed={!!basket.order}
              onPick={(next) => {
                command.changed();
                serve(next);
              }}
            />
          }
          total={
            <BasketTotal
              total={total}
              via={via}
              refusal={command.failure}
              busy={command.busy}
              onVia={(next) => {
                command.changed();
                setVia(next);
              }}
              onSell={() => command.run()}
            />
          }
        >
          {lines.length > 0 ? (
            <BasketLines
              lines={lines}
              onChange={(one, pieces) => change(withPieces(basket, one, pieces))}
              onClear={clear}
            />
          ) : (
            <p className="text-sm text-muted-foreground">{m.cnt_order_empty()}</p>
          )}
        </TillOrder>
      }
      bar={
        total > 0 && (
          <OpenBasket count={countOf(basket)} total={total} onOpen={() => setOpen(true)} />
        )
      }
    />
  );
}

const OpenBasket = ({
  count,
  total,
  onOpen,
}: {
  count: number;
  total: number;
  onOpen: () => void;
}) => (
  <Button variant="primary" size="lg" className="min-h-12 justify-between" onClick={onOpen}>
    <span>{m.cnt_order_count({ count: formatNumber(count) })}</span>
    <span className="tabular">{formatRupiah(total)}</span>
  </Button>
);

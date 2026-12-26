import type { CanteenStall, StallBuyer } from "@cendekia/api-client/canteen";
import { formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Field } from "@cendekia/ui/components/field";
import { Notice } from "@cendekia/ui/components/notice";
import { NumberStepper } from "@cendekia/ui/components/number-stepper";
import { Block } from "@cendekia/ui/components/page";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { CheckCircleIcon, ShoppingBagIcon, WifiSlashIcon } from "@phosphor-icons/react";
import { useRef, useState } from "react";

import { errorMessage } from "~/api/errors";
import { PupilFinder } from "~/components/desk/pupil-finder";
import { ListState } from "~/components/directory/directory-card";

import { canteenApi } from "../hooks/canteen-api";
import { type Sold, useTill } from "../hooks/use-till";
import { type Cart, emptyCart, linesOf, mostOfOne, sumsOf, withQuantity } from "../model/cart";
import { leftFor } from "../model/waiting-sale";
import { MenuTiles } from "./menu-tiles";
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
  const finder = useRef<Pick<HTMLInputElement, "focus">>(null);
  const { total, counted } = sumsOf(stall.menu, cart);
  const left = buyer && leftFor(buyer, till.waiting);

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
  }
  const button = (
    <Button
      variant="primary"
      className="min-h-12 text-base"
      disabled={!buyer || total === 0}
      loading={till.busy}
      onClick={() => void sell()}
    >
      {total > 0 ? m.cnt_sell_for({ amount: formatRupiah(total) }) : m.cnt_sell()}
    </Button>
  );
  return (
    <div className="flex flex-col gap-3">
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
      {sold && <Receipt sold={sold} left={leftFor(sold.buyer, till.waiting)} />}
      <Block className="grid items-start gap-3 @4xl:grid-cols-[3fr_2fr]">
        <Card>
          <CardHeader icon={<ShoppingBagIcon />} title={m.cnt_menu()} />
          {stall.menu.length > 0 ? (
            <MenuTiles
              menu={stall.menu}
              cart={cart}
              onAdd={(id) => {
                change(withQuantity(cart, id, (cart.picks[id] ?? 0) + 1));
                // A USB card reader types into the field that has the cursor; on a phone it would open the keyboard.
                if (window.matchMedia("(pointer: fine)").matches) finder.current?.focus();
              }}
            />
          ) : (
            <EmptyState
              title={m.cnt_menu_none()}
              description={m.cnt_menu_none_hint()}
              action={<Button onClick={onMenu}>{m.cnt_menu_change()}</Button>}
            />
          )}
        </Card>
        <div className="flex min-w-0 flex-col gap-3">
          <CartCard {...{ stall, cart, total }} onChange={change} />
          {buyer ? (
            <BuyerCard
              buyer={buyer}
              left={left ?? 0}
              tooMuch={till.offline && counted > (left ?? 0)}
              onChange={() => pick(undefined)}
            />
          ) : (
            <ListState
              // What was read before the connection went is still good to sell with.
              query={till.buyers.data ? { ...till.buyers, isError: false } : till.buyers}
              explain={errorMessage}
            >
              {({ items }) => (
                <PupilFinder
                  ref={finder}
                  pupils={items.map((one) => ({
                    key: one.studentId,
                    name: one.name,
                    className: one.className,
                    aside: (
                      <span className="text-sm text-muted-foreground tabular">
                        {formatRupiah(leftFor(one, till.waiting))}
                      </span>
                    ),
                  }))}
                  onPick={(id) => pick(items.find(({ studentId }) => studentId === id))}
                  onCard={async (code) => {
                    if (till.offline) return m.cnt_card_offline();
                    try {
                      pick(await canteenApi.buyerOf(unit, stall.id, code));
                      return undefined;
                    } catch (error) {
                      return errorMessage(error);
                    }
                  }}
                />
              )}
            </ListState>
          )}
          {till.refusal && (
            <p role="alert" className="text-sm text-destructive-ink">
              {till.refusal}
            </p>
          )}
          <div className="hidden flex-col sm:flex">{button}</div>
        </div>
      </Block>
      <ActionDock>{button}</ActionDock>
    </div>
  );
}

/** On a phone the cashier pressed far below it, and the next purchase starts up here too. */
const reveal = (node: HTMLElement | null) => node?.scrollIntoView?.({ block: "start" });

/** Stays until the next purchase, so that the pupil can read it too. */
function Receipt({ sold: { buyer, amount, kept }, left }: { sold: Sold; left: number }) {
  return (
    <output
      ref={reveal}
      className="flex scroll-mt-20 items-center gap-4 rounded-xl bg-card p-4 shadow-card"
    >
      {kept ? (
        <WifiSlashIcon aria-hidden weight="fill" className="size-9 shrink-0 text-warning" />
      ) : (
        <CheckCircleIcon aria-hidden weight="fill" className="size-9 shrink-0 text-success" />
      )}
      <span className="min-w-0 flex-1">
        <span className="block text-lg font-semibold wrap-anywhere">{buyer.name}</span>
        <span className="block text-sm text-muted-foreground">
          {kept ? m.cnt_kept() : m.cnt_left_today({ amount: formatRupiah(left) })}
        </span>
      </span>
      <span className="shrink-0 text-lg font-semibold tabular">{formatRupiah(amount)}</span>
    </output>
  );
}

function CartCard({
  stall,
  cart,
  total,
  onChange,
}: {
  stall: CanteenStall;
  cart: Cart;
  total: number;
  onChange: (cart: Cart) => void;
}) {
  return (
    <Card>
      <CardHeader icon={<ShoppingBagIcon />} title={m.cnt_cart()} />
      <CardBody className="flex flex-col gap-4">
        <ul className="divide-y empty:hidden">
          {linesOf(stall.menu, cart).map(({ item, quantity }) => (
            <li key={item.id} className="flex items-center justify-between gap-3 py-2 text-sm">
              <span className="min-w-0">
                <span className="block font-medium wrap-anywhere">{item.name}</span>
                <span className="text-muted-foreground tabular">
                  {formatRupiah(item.price * quantity)}
                </span>
              </span>
              <NumberStepper
                label={item.name}
                max={mostOfOne}
                value={quantity}
                onValueChange={(next) => onChange(withQuantity(cart, item.id, next))}
              />
            </li>
          ))}
        </ul>
        <Field label={m.cnt_other_amount()}>
          <RupiahInput
            value={cart.other}
            onValueChange={(other) => onChange({ ...cart, other: Math.min(other, 10_000_000) })}
          />
        </Field>
        <p className="flex items-baseline justify-between gap-3 border-t pt-4">
          <span className="text-sm text-muted-foreground">{m.cnt_total()}</span>
          <span className="text-2xl font-semibold tabular">{formatRupiah(total)}</span>
        </p>
      </CardBody>
    </Card>
  );
}

function BuyerCard({
  buyer: { name, className },
  left,
  tooMuch,
  onChange,
}: {
  buyer: StallBuyer;
  left: number;
  tooMuch: boolean;
  onChange: () => void;
}) {
  return (
    <Card>
      <CardBody className="flex flex-col gap-3">
        <div className="flex items-start justify-between gap-3">
          <div className="min-w-0">
            <p className="text-lg font-semibold wrap-anywhere">{name}</p>
            <p className="text-sm text-muted-foreground">{className}</p>
            <p className="mt-1 text-sm">{m.cnt_left_today({ amount: formatRupiah(left) })}</p>
          </div>
          <Button className="shrink-0 pointer-coarse:min-h-11" onClick={onChange}>
            {m.cnt_other_pupil()}
          </Button>
        </div>
        {tooMuch && (
          <p role="alert" className="text-sm text-warning-ink">
            {m.cnt_too_much_offline()}
          </p>
        )}
      </CardBody>
    </Card>
  );
}

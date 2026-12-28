import type { StallMenuItem } from "@cendekia/api-client/canteen";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { NumberStepper } from "@cendekia/ui/components/number-stepper";
import { CheckCircleIcon, TrashIcon, WifiSlashIcon } from "@phosphor-icons/react";
import type { ReactNode } from "react";

import type { Sold } from "../hooks/use-till";
import { type Cart, emptyCart, linesOf, mostOfOne, withQuantity } from "../model/cart";

/** What was picked, each with its number. */
export function OrderLines({
  menu,
  cart,
  onChange,
}: {
  menu: readonly StallMenuItem[];
  cart: Cart;
  onChange: (cart: Cart) => void;
}) {
  return (
    <>
      <ul className="divide-y">
        {linesOf(menu, cart).map(({ item, quantity }) => (
          <Line key={item.id} name={item.name} amount={item.price * quantity}>
            <NumberStepper
              label={item.name}
              max={mostOfOne}
              value={quantity}
              onValueChange={(next) => onChange(withQuantity(cart, item.id, next))}
            />
          </Line>
        ))}
        {cart.other > 0 && (
          <Line name={m.pkt_off_menu()} amount={cart.other}>
            <Button
              size="icon"
              variant="ghost"
              className="shrink-0 pointer-coarse:size-11"
              aria-label={m.cnt_other_remove()}
              onClick={() => onChange({ ...cart, other: 0 })}
            >
              <TrashIcon aria-hidden />
            </Button>
          </Line>
        )}
      </ul>
      <Button
        size="sm"
        variant="ghost"
        className="mt-1 -ml-3 pointer-coarse:min-h-11"
        onClick={() => onChange(emptyCart)}
      >
        {m.cnt_order_clear()}
      </Button>
    </>
  );
}

const Line = ({
  name,
  amount,
  children,
}: {
  name: string;
  amount: number;
  children: ReactNode;
}) => (
  <li className="flex min-h-14 items-center justify-between gap-3 py-2 text-sm">
    <span className="min-w-0">
      <span className="block font-medium wrap-anywhere">{name}</span>
      <span className="text-muted-foreground tabular">{formatRupiah(amount)}</span>
    </span>
    {children}
  </li>
);

/** The total and the one button that ends the order. */
export function OrderTotal({
  total,
  refusal,
  tooMuch,
  ready,
  busy,
  onSell,
}: {
  total: number;
  refusal?: string;
  /** More than what was left when the connection went. */
  tooMuch: boolean;
  ready: boolean;
  busy: boolean;
  onSell: () => void;
}) {
  return (
    <>
      {refusal && (
        <p role="alert" className="text-sm text-destructive-ink">
          {refusal}
        </p>
      )}
      {tooMuch && (
        <p role="alert" className="text-sm text-warning-ink">
          {m.cnt_too_much_offline()}
        </p>
      )}
      <p className="flex items-baseline justify-between gap-3">
        <span className="text-sm text-muted-foreground">{m.cnt_total()}</span>
        <span className="text-2xl font-semibold tabular">{formatRupiah(total)}</span>
      </p>
      <Button
        variant="primary"
        size="lg"
        className="min-h-12"
        disabled={!ready}
        loading={busy}
        onClick={onSell}
      >
        {total > 0 ? m.cnt_sell_for({ amount: formatRupiah(total) }) : m.cnt_sell()}
      </Button>
    </>
  );
}

/** Stays until the next purchase, so that the pupil can read it too. */
export function Receipt({ sold: { buyer, amount, kept }, left }: { sold: Sold; left: number }) {
  return (
    <output className="flex items-center gap-3 py-1">
      {kept ? (
        <WifiSlashIcon aria-hidden weight="fill" className="size-9 shrink-0 text-warning" />
      ) : (
        <CheckCircleIcon aria-hidden weight="fill" className="size-9 shrink-0 text-success" />
      )}
      <span className="min-w-0 flex-1">
        <span className="flex items-baseline justify-between gap-3">
          <span className="text-lg font-semibold wrap-anywhere">{buyer.name}</span>
          <span className="shrink-0 text-lg font-semibold tabular">{formatRupiah(amount)}</span>
        </span>
        <span className="block text-sm text-muted-foreground">
          {kept ? m.cnt_kept() : m.cnt_left_today({ amount: formatRupiah(left) })}
        </span>
      </span>
    </output>
  );
}

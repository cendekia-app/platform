import type { StallMenuItem } from "@cendekia/api-client/canteen";
import { formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Input } from "@cendekia/ui/components/input";
import { cn } from "@cendekia/ui/lib/utils";
import { CalculatorIcon } from "@phosphor-icons/react";
import { type ReactNode, useState } from "react";

import type { Cart } from "../model/cart";

/** A menu that fits on the screen needs no search. */
const searchFrom = 13;

/** The menu as large targets; every press adds one. The last one takes an amount that is not on the menu. */
export function MenuTiles({
  menu,
  cart,
  onAdd,
  onOther,
}: {
  menu: readonly StallMenuItem[];
  cart: Cart;
  onAdd: (item: string) => void;
  onOther: () => void;
}) {
  const [text, setText] = useState("");
  const wanted = text.trim().toLowerCase();
  const shown = menu.filter(({ name }) => name.toLowerCase().includes(wanted));
  return (
    <section aria-label={m.cnt_menu()} className="flex flex-col gap-3">
      {menu.length >= searchFrom && (
        <Input
          type="search"
          autoComplete="off"
          aria-label={m.cnt_find_item()}
          placeholder={m.cnt_find_item()}
          value={text}
          onChange={(event) => setText(event.target.value)}
        />
      )}
      {shown.length === 0 && menu.length > 0 && (
        <output className="text-sm text-muted-foreground">{m.cnt_item_unknown()}</output>
      )}
      <div className="grid grid-cols-[repeat(auto-fill,minmax(7.5rem,1fr))] gap-2">
        {shown.map(({ id, name, price }) => {
          const quantity = cart.picks[id] ?? 0;
          return (
            <Tile
              key={id}
              label={
                quantity > 0
                  ? m.cnt_tile_picked({ name, count: formatNumber(quantity) })
                  : m.cnt_tile({ name, price: formatRupiah(price) })
              }
              picked={quantity > 0 && formatNumber(quantity)}
              onPress={() => onAdd(id)}
            >
              <span className={cn("font-medium wrap-anywhere", quantity > 0 && "pr-8")}>
                {name}
              </span>
              <span className="tabular">{formatRupiah(price)}</span>
            </Tile>
          );
        })}
        <Tile label={m.cnt_other_amount()} picked={false} onPress={onOther}>
          <CalculatorIcon aria-hidden className="size-5 text-muted-foreground" />
          <span className="font-medium">{m.cnt_other_tile()}</span>
        </Tile>
      </div>
    </section>
  );
}

function Tile({
  label,
  picked,
  onPress,
  children,
}: {
  label: string;
  /** How many are in the order. */
  picked: string | false;
  onPress: () => void;
  children: ReactNode;
}) {
  return (
    <button
      type="button"
      aria-label={label}
      onClick={onPress}
      className={cn(
        "relative flex min-h-21 flex-col justify-between gap-1.5 rounded-lg bg-card p-3 text-left text-sm shadow-control transition-shadow outline-none hover:shadow-control-hover focus-visible:shadow-focus active:translate-y-px",
        picked && "bg-primary-soft text-primary-ink shadow-selected",
      )}
    >
      {children}
      {picked && (
        <span className="absolute top-2 right-2 grid h-7 min-w-7 place-items-center rounded-full bg-primary px-1.5 text-sm font-semibold text-primary-foreground tabular">
          {picked}
        </span>
      )}
    </button>
  );
}

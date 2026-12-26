import type { StallMenuItem } from "@cendekia/api-client/canteen";
import { formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { cn } from "@cendekia/ui/lib/utils";

import type { Cart } from "../model/cart";

/** The menu as large targets; every press adds one. */
export function MenuTiles({
  menu,
  cart,
  onAdd,
}: {
  menu: readonly StallMenuItem[];
  cart: Cart;
  onAdd: (item: string) => void;
}) {
  return (
    <div className="grid grid-cols-2 gap-2 p-4 pt-1 @md:grid-cols-3 @2xl:grid-cols-4">
      {menu.map(({ id, name, price }) => {
        const quantity = cart.picks[id] ?? 0;
        return (
          <button
            key={id}
            type="button"
            aria-label={
              quantity > 0
                ? m.cnt_tile_picked({ name, count: formatNumber(quantity) })
                : m.cnt_tile({ name, price: formatRupiah(price) })
            }
            onClick={() => onAdd(id)}
            className={cn(
              "relative flex min-h-20 flex-col justify-between gap-1.5 rounded-lg bg-card p-3 text-left text-sm shadow-control transition-shadow outline-none hover:shadow-control-hover focus-visible:shadow-focus active:translate-y-px",
              quantity > 0 && "bg-primary-soft text-primary-ink shadow-selected",
            )}
          >
            <span className={cn("font-medium wrap-anywhere", quantity > 0 && "pr-8")}>{name}</span>
            <span className="tabular">{formatRupiah(price)}</span>
            {quantity > 0 && (
              <span className="absolute top-2 right-2 grid h-7 min-w-7 place-items-center rounded-full bg-primary px-1.5 text-sm font-semibold text-primary-foreground tabular">
                {formatNumber(quantity)}
              </span>
            )}
          </button>
        );
      })}
    </div>
  );
}

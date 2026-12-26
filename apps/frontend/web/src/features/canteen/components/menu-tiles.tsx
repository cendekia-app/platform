import type { StallMenuItem } from "@cendekia/api-client/canteen";
import { formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { CalculatorIcon } from "@phosphor-icons/react";

import { Tile, TileGrid } from "~/components/desk/tiles";

import type { Cart } from "../model/cart";

/** The menu of a stall. The last tile takes an amount that is not on it. */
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
  return (
    <TileGrid
      label={m.cnt_menu()}
      items={menu.map(({ id, name }) => ({ key: id, name }))}
      tileOf={(key) => {
        const { name, price } = menu.find(({ id }) => id === key)!;
        const quantity = cart.picks[key] ?? 0;
        return (
          <Tile
            key={key}
            label={
              quantity > 0
                ? m.cnt_tile_picked({ name, count: formatNumber(quantity) })
                : m.cnt_tile({ name, price: formatRupiah(price) })
            }
            picked={quantity}
            onPress={() => onAdd(key)}
          >
            <span className="font-medium wrap-anywhere">{name}</span>
            <span className="tabular">{formatRupiah(price)}</span>
          </Tile>
        );
      }}
    >
      <Tile label={m.cnt_other_amount()} onPress={onOther}>
        <CalculatorIcon aria-hidden className="size-5 text-muted-foreground" />
        <span className="font-medium">{m.cnt_other_tile()}</span>
      </Tile>
    </TileGrid>
  );
}

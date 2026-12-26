import type { CoopOrder, CoopProduct, CoopVariant } from "@cendekia/api-client/coop";

import { sumRupiah } from "~/lib/rupiah";

/** What is about to be sold: how many of each size. An order fixes the prices of its sizes (0071 FR-015). */
export type Basket = {
  pieces: Readonly<Record<string, number>>;
  prices: Readonly<Record<string, number>>;
  order?: string;
};

export const emptyBasket: Basket = { pieces: {}, prices: {} };

/** A size with the name records give it, such as "Batik M". */
export type Goods = CoopVariant & { name: string; product: CoopProduct };

export const goodsOf = (products: readonly CoopProduct[]): Goods[] =>
  products.flatMap((product) =>
    product.variants.map((variant) => ({
      ...variant,
      name: `${product.name} ${variant.label}`.trim(),
      product,
    })),
  );

/** Never more than lies on the shelf. */
export function withPieces(basket: Basket, { id, quantity: shelf }: Goods, wanted: number): Basket {
  const { [id]: _, ...rest } = basket.pieces;
  const pieces = Math.min(wanted, shelf);
  return { ...basket, pieces: pieces > 0 ? { ...basket.pieces, [id]: pieces } : rest };
}

export const linesOf = (goods: readonly Goods[], { pieces, prices }: Basket) =>
  goods.flatMap((one) => {
    const quantity = pieces[one.id];
    return quantity ? [{ goods: one, quantity, price: prices[one.id] ?? one.price }] : [];
  });

export const totalOf = (goods: readonly Goods[], basket: Basket) =>
  sumRupiah(linesOf(goods, basket).map(({ price, quantity }) => price * quantity));

export const countOf = ({ pieces }: Basket) =>
  Object.values(pieces).reduce((sum, quantity) => sum + quantity, 0);

export const basketOf = ({ id, lines }: CoopOrder): Basket => ({
  order: id,
  pieces: Object.fromEntries(lines.map(({ variantId, quantity }) => [variantId, quantity])),
  prices: Object.fromEntries(lines.map(({ variantId, price }) => [variantId, price])),
});

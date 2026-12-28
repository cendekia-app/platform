import type { StallMenuItem } from "@cendekia/api-client/canteen";

import { sumRupiah } from "~/lib/rupiah";

/** What the cashier is about to sell: how many of each item, and an amount that is not on the menu. */
export type Cart = { picks: Readonly<Record<string, number>>; other: number };

export const emptyCart: Cart = { picks: {}, other: 0 };
export const mostOfOne = 100;

export function withQuantity(cart: Cart, item: string, quantity: number): Cart {
  const { [item]: _, ...rest } = cart.picks;
  const picks = quantity > 0 ? { ...cart.picks, [item]: Math.min(quantity, mostOfOne) } : rest;
  return { ...cart, picks };
}

/** What was picked, in the order of the menu. An item that left the menu falls out. */
export const linesOf = (menu: readonly StallMenuItem[], { picks }: Cart) =>
  menu.flatMap((item) => {
    const quantity = picks[item.id];
    return quantity ? [{ item, quantity }] : [];
  });

/** How many things are in the order; an amount off the menu is one. */
export const countOf = (menu: readonly StallMenuItem[], cart: Cart) =>
  linesOf(menu, cart).reduce((sum, { quantity }) => sum + quantity, cart.other > 0 ? 1 : 0);

/** The sum, and the part of it that counts for the limit of the day (0070 BR-002). */
export function sumsOf(menu: readonly StallMenuItem[], cart: Cart) {
  const lines = linesOf(menu, cart);
  const cost = (some: typeof lines) =>
    sumRupiah([...some.map(({ item, quantity }) => item.price * quantity), cart.other]);
  return { total: cost(lines), counted: cost(lines.filter(({ item }) => !item.learning)) };
}

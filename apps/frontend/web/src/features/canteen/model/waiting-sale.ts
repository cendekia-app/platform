import type { StallBuyer, StallMenuItem, StallSaleForm } from "@cendekia/api-client/canteen";
import { z } from "zod";

import { sumRupiah } from "~/lib/rupiah";

import { type Cart, linesOf, sumsOf } from "./cart";

/** A purchase the school does not have yet. The name is there to tell the cashier which one was refused. */
export const waitingSale = z.strictObject({
  /** The Idempotency-Key: however often it is sent, it is recorded once. */
  key: z.uuid(),
  soldAt: z.iso.datetime(),
  buyer: z.strictObject({ id: z.uuid(), name: z.string().max(200), className: z.string().max(50) }),
  items: z
    .array(z.strictObject({ itemId: z.uuid(), quantity: z.number().int().positive() }))
    .max(50),
  otherAmount: z.number().int().nonnegative(),
  total: z.number().int().positive(),
  /** The part that counts for the limit of the day. */
  counted: z.number().int().nonnegative(),
  /** Why the school refused it. It then waits for the cashier, not for a connection. */
  refused: z.string().optional(),
});
export type WaitingSale = z.infer<typeof waitingSale>;

export const newSale = (
  menu: readonly StallMenuItem[],
  cart: Cart,
  { studentId: id, name, className }: StallBuyer,
  now: Date,
): WaitingSale => ({
  key: crypto.randomUUID(),
  soldAt: now.toISOString(),
  buyer: { id, name, className },
  items: linesOf(menu, cart).map(({ item, quantity }) => ({ itemId: item.id, quantity })),
  otherAmount: cart.other,
  ...sumsOf(menu, cart),
});

/** `late` says that it waited on the device, so the limit of the day no longer stops it (0070 FR-013). */
export const formOf = (sale: WaitingSale, late: boolean): StallSaleForm => ({
  studentId: sale.buyer.id,
  items: sale.items,
  otherAmount: sale.otherAmount,
  total: sale.total,
  ...(late ? { soldAt: sale.soldAt } : {}),
});

/** What a pupil can still spend, less the purchases the school does not know of. */
export const leftFor = (buyer: StallBuyer, waiting: readonly WaitingSale[]) =>
  Math.max(
    0,
    buyer.spendable -
      sumRupiah(
        waiting
          .filter((sale) => sale.buyer.id === buyer.studentId && !sale.refused)
          .map(({ counted }) => counted),
      ),
  );

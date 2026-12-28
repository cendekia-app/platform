import { lockText, unlockText } from "~/lib/locked-text";

import { type WaitingSale, waitingSale } from "../model/waiting-sale";

/** The key outlives a sign-out (`forgetKeys`), because these purchases exist nowhere else. */
const lock = "unsent-sales";
const placeOf = (desk: string) => `sale:v1:${desk}:`;

/** Who sells at which stall. Another cashier on the same device does not see these purchases. */
export const deskOf = (account: string, unit: string, stall: string) =>
  JSON.stringify([account, unit, stall]);

function places(desk: string) {
  try {
    return Object.keys(localStorage).filter((place) => place.startsWith(placeOf(desk)));
  } catch {
    return []; // Browser storage is disabled.
  }
}

async function readSale(place: string): Promise<WaitingSale[]> {
  try {
    const text = await unlockText(lock, place, localStorage.getItem(place) ?? "");
    return [waitingSale.parse(JSON.parse(text))];
  } catch {
    return []; // Damaged, or locked with a key that is gone: nobody can read it any more.
  }
}

/** The purchases this device still keeps, oldest first. Each has a place of its own, so two tabs never overwrite one. */
export async function readSales(desk: string): Promise<WaitingSale[]> {
  const sales = await Promise.all(places(desk).map(readSale));
  return sales.flat().toSorted((a, b) => a.soldAt.localeCompare(b.soldAt));
}

/** Without storage a purchase lives as long as the page. */
export async function keepSale(desk: string, sale: WaitingSale) {
  const place = placeOf(desk) + sale.key;
  try {
    localStorage.setItem(place, await lockText(lock, place, JSON.stringify(sale)));
  } catch {
    /* Browser storage is disabled or full. */
  }
}

export function dropSale(desk: string, { key }: WaitingSale) {
  try {
    localStorage.removeItem(placeOf(desk) + key);
  } catch {
    /* Browser storage is disabled. */
  }
}

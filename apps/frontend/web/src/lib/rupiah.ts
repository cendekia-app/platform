import { formatRupiah } from "@cendekia/i18n";

/** Reject imprecise input and keep arithmetic exact until a display or export needs a number. */
export function asRupiah(value: number): bigint {
  if (!Number.isSafeInteger(value)) throw new RangeError("Expected safe integer rupiah");
  return BigInt(value);
}

export function rupiahNumber(value: bigint): number {
  const result = Number(value);
  if (!Number.isSafeInteger(result))
    throw new RangeError("Rupiah total exceeds safe integer range");
  return result;
}

export function sumRupiah(values: readonly number[]): number {
  let total = 0n;
  for (const value of values) total += asRupiah(value);
  return rupiahNumber(total);
}

export function compareRupiah(a: number, b: number): number {
  return a === b ? 0 : a < b ? -1 : 1;
}

/** An amount inside a sentence or a narrow tile, where "Rp" must not end up on another line than its number. */
export const unbroken = (amount: number) => formatRupiah(amount).replace(" ", "\u00a0");

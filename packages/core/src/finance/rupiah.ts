/**
 * Rupiah amounts. Money is integer rupiah end to end, as in the backend (value.Rupiah): never a float,
 * and rupiah has no minor unit in practice.
 */

/** Whether n is a valid rupiah amount: a whole number of rupiah, zero or more. */
export function isRupiah(n: number): boolean {
  return Number.isSafeInteger(n) && n >= 0;
}

/**
 * Reads what a person types as an amount ("Rp 1.250.000", "1250000", "1.250.000") and returns whole rupiah, or
 * null when it is not one: decimals ("1.250,50"), negative numbers, letters and empty input are refused.
 */
export function parseRupiah(input: string): number | null {
  const s = input
    .trim()
    .replace(/^rp\.?\s*/i, "")
    .replace(/\s/g, "");
  if (!/^\d{1,3}(\.\d{3})*$|^\d+$/.test(s)) return null;
  const n = Number(s.replaceAll(".", ""));
  return isRupiah(n) ? n : null;
}

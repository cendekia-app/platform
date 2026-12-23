import { compactParts } from "./number";

/** Formats rupiah the Indonesian way, identical to the backend's Rupiah.String: "Rp 1.250.000", "-Rp 5.000". */
export function formatRupiah(amount: number): string {
  if (!Number.isSafeInteger(amount)) throw new RangeError(`not a whole rupiah amount: ${amount}`);
  const digits = Math.abs(amount)
    .toString()
    .replace(/\B(?=(\d{3})+(?!\d))/g, ".");
  return `${amount < 0 ? "-" : ""}Rp ${digits}`;
}

/**
 * Short rupiah for overview surfaces (KPI cards, chart headlines, axes): 186935000 → "Rp 186,9 jt", 750000 →
 * "Rp 750 rb", −240000 → "−Rp 240 rb", with non-breaking spaces so the figure never wraps. Tables, forms, receipts,
 * ledgers and cash a person counts keep `formatRupiah`; a surface that shows small sums in full checks
 * `Math.abs(amount) < 1_000_000` itself and calls `formatRupiah` for those.
 */
export function formatRupiahCompact(amount: number | bigint): string {
  if (typeof amount === "number" && !Number.isSafeInteger(amount)) {
    throw new RangeError(`not a whole rupiah amount: ${amount}`);
  }
  const { sign, figure } = compactParts(amount);
  return `${sign}Rp ${figure}`;
}

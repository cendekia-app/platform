/** "1.250.000" and "12,5": dots between thousands, a comma before decimals. */
export function formatNumber(n: number, maximumFractionDigits = 2): string {
  return new Intl.NumberFormat("id-ID", { maximumFractionDigits }).format(n);
}

const COMPACT = new Intl.NumberFormat("id-ID", { notation: "compact", maximumFractionDigits: 1 });
const MINUS = "−";
const NBSP = " ";

/**
 * Splits a value into its sign ("−" or "") and its unsigned compact figure ("186,9 jt"). The figure is rebuilt from
 * the parts so the space before the unit is always a non-breaking one, whatever the runtime's ICU puts there.
 */
export function compactParts(value: number | bigint): { sign: string; figure: string } {
  const parts = COMPACT.formatToParts(value);
  const unit = parts.find((p) => p.type === "compact")?.value;
  const digits = parts
    .filter((p) => p.type !== "compact" && p.type !== "literal" && p.type !== "minusSign")
    .map((p) => p.value)
    .join("");
  return {
    sign: value < 0 && digits !== "0" ? MINUS : "",
    figure: unit ? `${digits}${NBSP}${unit}` : digits,
  };
}

/**
 * Short Indonesian figure for axes, chips and tiles: 750000 → "750 rb", 186935000 → "186,9 jt", 2.4e9 → "2,4 M",
 * 3.5e12 → "3,5 T", −240000 → "−240 rb". At most one decimal, no trailing ",0", a non-breaking space before the
 * unit, and no unit below 1.000. Counts a person reads one by one stay in full with `formatNumber`.
 */
export function formatCompact(n: number | bigint): string {
  const { sign, figure } = compactParts(n);
  return `${sign}${figure}`;
}

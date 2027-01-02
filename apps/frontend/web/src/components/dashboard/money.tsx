import { compactParts, formatNumber, formatRupiah } from "@cendekia/i18n";
import { cn } from "@cendekia/ui/lib/utils";

const SIZE = {
  inherit: { num: "max-w-full flex-wrap", rp: "text-[max(0.75rem,0.55em)] leading-none" },
  md: { num: "text-base", rp: "text-xs" },
  lg: { num: "text-2xl tracking-tight", rp: "text-base" },
  xl: { num: "text-3xl tracking-display", rp: "text-lg" },
} as const;

/** Below this there is no unit to shorten to, so the amount shows in full. */
const COMPACT_FROM = 1_000;

/**
 * Rupiah figure: a smaller "Rp", tabular digits. `compact` shortens amounts from 1 rb up ("Rp 750 rb", "Rp 186,9 jt") for
 * tiles and headlines, as `formatRupiahCompact` does; the full amount stays in the tooltip and is what screen readers hear. Leave it off wherever the amount is
 * checked or reconciled.
 */
export function Money({
  value,
  size = "md",
  compact = false,
}: {
  value: number;
  size?: keyof typeof SIZE;
  compact?: boolean;
}) {
  const abs = Math.abs(Math.round(value));
  const sign = value < 0 ? "−" : "";
  const cls = cn("inline-flex items-baseline font-semibold tabular", SIZE[size].num);
  if (compact && abs >= COMPACT_FROM) {
    const full = formatRupiah(Math.round(value));
    const [number, unit] = compactParts(abs).figure.split("\u00a0");
    return (
      <span title={full} className={cls}>
        <span aria-hidden="true" className="contents">
          <span className={cn("mr-1 font-medium", SIZE[size].rp)}>{sign}Rp</span>
          <span>{number}</span>
          <span className={cn("ml-1 font-medium", SIZE[size].rp)}>{unit}</span>
        </span>
        <span className="sr-only">{full}</span>
      </span>
    );
  }
  return (
    <span className={cls}>
      <span className={cn("mr-1 font-medium", SIZE[size].rp)}>{sign}Rp</span>
      <span>{formatNumber(abs)}</span>
    </span>
  );
}

import { cn } from "@cendekia/ui/lib/utils";
import { ArrowDownRightIcon, ArrowUpRightIcon } from "@heroicons/react/16/solid";

/** "+1,4" or "−2": the sign carries the direction, so the figure reads without colour. */
export const signed = (value: number) =>
  `${value >= 0 ? "+" : "−"}${Math.abs(value).toLocaleString("id-ID", { maximumFractionDigits: 1 })}`;

/**
 * Change against the previous period as a small pill. The arrow and the sign carry the direction, so it reads
 * without colour. `good` says which direction is good news: fewer late arrivals is green though the number fell.
 */
export function TrendPill({
  value,
  good = "up",
  suffix = "%",
  className,
}: {
  value: number;
  good?: "up" | "down";
  suffix?: string;
  className?: string;
}) {
  const up = value >= 0;
  const positive = up === (good === "up");
  const Arrow = up ? ArrowUpRightIcon : ArrowDownRightIcon;
  return (
    <span
      className={cn(
        "inline-flex h-6 shrink-0 items-center gap-0.5 rounded-md px-1.5 text-xs font-semibold tabular ring-1 ring-inset",
        positive
          ? "bg-success-soft text-success-ink ring-success/20"
          : "bg-destructive-soft text-destructive-ink ring-destructive/20",
        className,
      )}
    >
      <Arrow aria-hidden className="size-3.5" />
      <span>
        {signed(value)}
        {suffix}
      </span>
    </span>
  );
}

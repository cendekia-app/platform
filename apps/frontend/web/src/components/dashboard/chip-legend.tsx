import { type ChartTone, TONE_BG } from "@cendekia/ui/charts/use-chart-colors";
import { cn } from "@cendekia/ui/lib/utils";
import type { ReactNode } from "react";

export type LegendItem = { label: string; tone: ChartTone | "track"; value?: ReactNode };

/** Legend as chips: dot, name, value. Reads without colour because of the value. */
export function ChipLegend({ items, className }: { items: LegendItem[]; className?: string }) {
  return (
    <div className={cn("flex flex-wrap gap-2 text-sm", className)}>
      {items.map((i) => (
        <span key={i.label} className="flex h-8 items-center gap-2 rounded-lg bg-subtle px-2.5">
          <span aria-hidden className={cn("size-2.5 rounded-full", TONE_BG[i.tone])} />
          <span className="text-muted-foreground">{i.label}</span>
          {i.value !== undefined && <span className="tabular font-semibold">{i.value}</span>}
        </span>
      ))}
    </div>
  );
}

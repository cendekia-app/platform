import { TickMeter } from "@cendekia/ui/charts/tick-meter";
import { Card } from "@cendekia/ui/components/card";
import { figureGlyph } from "@cendekia/ui/lib/glyph-for";
import { cn } from "@cendekia/ui/lib/utils";
import type { ReactNode } from "react";

export type Kpi = {
  label: ReactNode;
  value: ReactNode;
  foot?: ReactNode;
  aside?: ReactNode;
  icon?: ReactNode;
  /** Tick meter under the figure, 0-100. */
  meter?: number;
  meterTone?: string;
  /** Caption above the meter: what it measures, and the reading on the right. */
  meterLabel?: [ReactNode, ReactNode];
};

/**
 * KPI row in the dashboard's card style: brand tile, label, figure, then context. Two columns on
 * phones, the full row on wide screens. Meters show only when every tile in the row has one, so tiles
 * keep the same shape; otherwise a meter's caption and reading become a plain line under the figure.
 */
export function KpiStrip({ items, className }: { items: Kpi[]; className?: string }) {
  const meters = items.length > 0 && items.every((k) => k.meter !== undefined);
  return (
    <div
      className={cn(
        "grid grid-cols-2 gap-3 *:last:odd:col-span-2 @3xl:*:last:odd:col-span-1",
        items.length >= 4 ? "@4xl:grid-cols-4" : "@3xl:grid-cols-3",
        className,
      )}
    >
      {items.map((k, index) => {
        const Glyph = figureGlyph(typeof k.label === "string" ? k.label : "");
        const key = typeof k.label === "string" ? `${k.label}-${String(index)}` : String(index);
        return (
          <Card key={key} className="@container">
            <div className="flex min-w-0 flex-1 flex-col gap-3 p-4 @3xs:gap-4 @3xs:p-5">
              <div className="flex items-start justify-between gap-3">
                <span
                  aria-hidden="true"
                  className="grid size-8 shrink-0 place-items-center rounded-lg bg-kpi-tile text-white @3xs:size-10 [&_svg]:size-4 @3xs:[&_svg]:size-5"
                >
                  {k.icon ?? <Glyph />}
                </span>
                {k.aside && <div className="flex shrink-0 items-center gap-1.5">{k.aside}</div>}
              </div>
              <div className="flex min-w-0 flex-col gap-1.5">
                <div className="truncate text-sm text-muted-foreground">{k.label}</div>
                <div className="min-w-0">{k.value}</div>
                {k.foot && <div className="min-w-0">{k.foot}</div>}
                {!meters && k.meter !== undefined && k.meterLabel && (
                  <div className="min-w-0 text-xs text-muted-foreground">
                    {k.meterLabel[0]}{" "}
                    <span className="font-medium text-foreground tabular">{k.meterLabel[1]}</span>
                  </div>
                )}
              </div>
              {meters && k.meter !== undefined && (
                <div className="mt-auto flex flex-col gap-1.5">
                  {k.meterLabel && (
                    <div className="flex items-baseline justify-between gap-2 text-sm text-muted-foreground">
                      <span className="truncate">{k.meterLabel[0]}</span>
                      <span className="shrink-0 font-medium text-foreground tabular">
                        {k.meterLabel[1]}
                      </span>
                    </div>
                  )}
                  <TickMeter value={k.meter} tone={k.meterTone} />
                </div>
              )}
            </div>
          </Card>
        );
      })}
    </div>
  );
}

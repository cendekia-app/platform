import { Progress } from "@cendekia/ui/components/progress";
import { figureGlyph } from "@cendekia/ui/lib/glyph-for";
import { cn } from "@cendekia/ui/lib/utils";
import type { ComponentProps, ReactNode } from "react";

import { TrendPill } from "~/components/dashboard/trend-pill";

export type Figure = {
  label: string;
  value: ReactNode;
  /** Muted suffix after the figure, such as "/ 95" or "murid". */
  of?: ReactNode;
  foot?: ReactNode;
  /** Needs someone: an amber marker before the label and the figure in warning ink. */
  warn?: boolean;
  /** Change against the previous period, in percent unless `deltaSuffix` says otherwise. */
  delta?: number;
  deltaSuffix?: string;
  /** Which direction of `delta` is good news. */
  good?: "up" | "down";
  meter?: number;
  meterTone?: ComponentProps<typeof Progress>["tone"];
  /** Glyph on the brand tile that opens the card; without one, a glyph is read from the label. */
  icon?: ReactNode;
};

/**
 * The page's few numbers, drawn like the dashboard's KPI cards: brand tile, change pill, label,
 * figure, optional meter, and a aligned footer line.
 */
export function FigureStrip({ items, className }: { items: Figure[]; className?: string }) {
  const footOf = (f: Figure) =>
    f.foot ?? (f.delta !== undefined ? "dibanding periode lalu" : undefined);
  const feet = items.every((f) => footOf(f) !== undefined);
  const cols =
    items.length <= 1
      ? "grid-cols-1"
      : items.length >= 4
        ? "grid-cols-2 *:last:odd:col-span-2 @5xl:*:last:odd:col-span-1 @5xl:grid-cols-4"
        : items.length === 3
          ? "grid-cols-2 *:last:odd:col-span-2 @5xl:*:last:odd:col-span-1 @5xl:grid-cols-3"
          : "grid-cols-2";

  return (
    <div className={cn("grid gap-3", cols, className)}>
      {items.map((f) => {
        const Glyph = figureGlyph(f.label);
        const foot = footOf(f);
        return (
          <div
            key={f.label}
            className="@container flex min-w-0 flex-col overflow-hidden rounded-xl bg-card shadow-card"
          >
            <div className="flex flex-col gap-3 p-4 @3xs:gap-4 @3xs:p-5 @3xs:pb-4">
              <div className="flex items-start justify-between gap-3">
                <span
                  aria-hidden
                  className="grid size-8 shrink-0 place-items-center rounded-lg bg-kpi-tile text-white @3xs:size-10 [&_svg]:size-4 @3xs:[&_svg]:size-5"
                >
                  {f.icon ?? <Glyph />}
                </span>
                {f.delta !== undefined && (
                  <span className="hidden @3xs:block">
                    <TrendPill value={f.delta} good={f.good} suffix={f.deltaSuffix} />
                  </span>
                )}
              </div>
              <div className="flex min-w-0 flex-1 flex-col gap-1.5">
                <span className="flex min-w-0 items-center gap-2 text-sm text-muted-foreground">
                  {f.warn && (
                    <span
                      aria-hidden
                      className="size-1.5 shrink-0 rounded-full bg-warning ring-4 ring-warning/15"
                    />
                  )}
                  <span className="truncate">{f.label}</span>
                </span>
                <span className="flex min-w-0 items-baseline gap-1.5">
                  <span
                    className={cn(
                      "truncate text-lg leading-none font-semibold tracking-tight tabular @3xs:text-3xl",
                      f.warn && "text-warning-ink",
                    )}
                  >
                    {f.value}
                  </span>
                  {f.of && (
                    <span className="truncate text-xs text-faint-foreground tabular @3xs:text-sm">
                      {f.of}
                    </span>
                  )}
                </span>
              </div>
              {f.meter !== undefined && (
                <Progress
                  value={f.meter}
                  tone={f.meterTone ?? (f.warn ? "warning" : "primary")}
                  aria-label={f.label}
                />
              )}
              {!feet && foot && (
                <span className="-mt-1 truncate text-xs text-muted-foreground @3xs:text-sm">
                  {foot}
                </span>
              )}
            </div>
            {feet && (
              <div className="mt-auto flex min-h-11 items-center border-t border-border/70 px-4 py-2.5 text-xs @3xs:px-5 @3xs:text-sm">
                <span className="min-w-0 flex-1 truncate text-muted-foreground">{foot}</span>
              </div>
            )}
          </div>
        );
      })}
    </div>
  );
}

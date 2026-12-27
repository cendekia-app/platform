import type { ReactNode } from "react";

import { figureGlyph } from "../lib/glyph-for";
import { cn } from "../lib/utils";
import { Progress, type ProgressTone } from "./progress";
import { TrendPill } from "./trend-pill";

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
  meterTone?: ProgressTone;
  /** Glyph on the brand tile that opens the card; without one, a glyph is read from the label. */
  icon?: ReactNode;
};

function footOf(f: Figure): ReactNode {
  return f.foot ?? (f.delta !== undefined ? "dibanding periode lalu" : undefined);
}

/**
 * The page's few numbers, drawn like the dashboard's KPI cards: brand tile and change pill, label, figure,
 * optional meter, then a footer line so a row of mixed cards lines up. An amount wraps rather than losing digits. Two columns on phones, the full row on wide screens.
 */
export function FigureStrip({ items, className }: { items: Figure[]; className?: string }) {
  const feet = items.length > 0 && items.every((f) => footOf(f) !== undefined);
  const gridCols =
    items.length >= 4 ? "@5xl:grid-cols-4" : items.length === 3 ? "@4xl:grid-cols-3" : "";

  return (
    <div
      className={cn(
        "grid gap-3 min-[340px]:grid-cols-2 min-[340px]:*:last:odd:col-span-2",
        items.length === 3 ? "@4xl:*:last:odd:col-span-1" : "@5xl:*:last:odd:col-span-1",
        gridCols,
        className,
      )}
    >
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
                  aria-hidden="true"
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
              <div className="flex min-w-0 items-end gap-3">
                <div className="flex min-w-0 flex-1 flex-col gap-1.5">
                  <span className="flex min-w-0 items-center gap-2 text-sm text-muted-foreground">
                    {f.warn && (
                      <span
                        aria-hidden="true"
                        className="size-1.5 shrink-0 rounded-full bg-warning ring-4 ring-warning/15"
                      />
                    )}
                    <span className="truncate">{f.label}</span>
                  </span>
                  <span className="flex min-w-0 items-baseline gap-1.5">
                    <span
                      className={cn(
                        "min-w-0 text-lg leading-tight font-semibold tracking-tight wrap-anywhere tabular @3xs:text-3xl",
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
              </div>
              {f.meter !== undefined && (
                <Progress
                  aria-label={f.label}
                  value={f.meter}
                  tone={f.meterTone ?? (f.warn ? "warning" : "primary")}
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

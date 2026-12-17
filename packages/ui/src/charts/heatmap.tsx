import { useReducedMotion } from "motion/react";
import * as motion from "motion/react-m";
import type { CSSProperties } from "react";

import { EASE } from "../lib/motion";
import { cn } from "../lib/utils";
import { heatColumns, heatRowHeight, heatScale, type HeatmapRow } from "./heatmap-model";

export type { HeatmapRow } from "./heatmap-model";

/** Five steps of the blue scale, each with a text colour that passes 4.5:1. Static names so Tailwind sees them. */
const STEP_BG = ["bg-scale-1", "bg-scale-2", "bg-scale-3", "bg-scale-5", "bg-scale-6"];
// Light mode: the scale darkens, so the last two steps take white. Dark mode: the scale lightens, so they take ink.
const STEP_TEXT = [
  "text-primary-ink dark:text-white",
  "text-primary-ink dark:text-white",
  "text-foreground dark:text-white",
  "text-white dark:text-background",
  "text-white dark:text-background",
];

/**
 * Heatmap as a plain grid: rows are groups top to bottom, columns are periods. Every cell prints its value, so the
 * shade only guides the eye and the chart reads in black and white. The legend under the grid names the range. Rows
 * grow to fill the card when a neighbour makes it taller.
 */
export function Heatmap({
  series,
  height = 240,
  unit = "",
}: {
  series: HeatmapRow[];
  height?: number;
  unit?: string;
}) {
  const { min, max, step } = heatScale(series);
  // Rows may differ in length (a grade with fewer classes): every row is laid against the same columns by period.
  const columns = heatColumns(series);
  const reduced = useReducedMotion();
  return (
    <figure
      className="flex min-w-0 flex-1 flex-col gap-2"
      style={{ "--row": `${heatRowHeight(height, series.length)}px` } as CSSProperties}
    >
      <div
        className="grid flex-1 grid-cols-label-n gap-1"
        style={{ "--cols": columns.length, "--rows": series.length } as CSSProperties}
      >
        {series.map((row, r) => (
          <div key={row.name} className="contents">
            <span className="flex items-center pr-2 text-xs text-muted-foreground">{row.name}</span>
            {columns.map((x, i) => {
              const d = row.data.find((cell) => cell.x === x);
              if (!d) return <span key={x} aria-hidden />;
              const s = step(d.y);
              return (
                <motion.span
                  key={x}
                  title={`${row.name}, ${d.x}: ${d.y}${unit}`}
                  className={cn(
                    "grid min-w-0 place-items-center rounded-lg text-xs font-medium tabular",
                    STEP_BG[s],
                    STEP_TEXT[s],
                  )}
                  initial={reduced ? false : { opacity: 0, scale: 0.92 }}
                  animate={{ opacity: 1, scale: 1 }}
                  transition={{
                    duration: 0.35,
                    delay: (r * columns.length + i) * 0.012,
                    ease: EASE,
                  }}
                >
                  <span className="truncate px-1">
                    {d.y}
                    {unit}
                  </span>
                </motion.span>
              );
            })}
          </div>
        ))}
        <span />
        {columns.map((c) => (
          <span key={c} className="pt-1 text-center text-xs text-faint-foreground">
            {c}
          </span>
        ))}
      </div>
      <figcaption className="flex items-center justify-end gap-1.5 text-xs text-faint-foreground tabular">
        <span>
          {min}
          {unit}
        </span>
        {STEP_BG.map((b) => (
          <span key={b} aria-hidden className={cn("h-2 w-4 rounded-full", b)} />
        ))}
        <span>
          {max}
          {unit}
        </span>
      </figcaption>
    </figure>
  );
}

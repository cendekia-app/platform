import { AnimatePresence } from "motion/react";
import * as motion from "motion/react-m";
import { type CSSProperties, useState } from "react";

import { EASE } from "../lib/motion";
import { cn } from "../lib/utils";

export type BarDatum = { label: string; value: number; secondary?: number; hint?: string };

/**
 * Column chart: neutral gradient columns on a dotted field, one highlighted column in a layered brand gradient
 * with an ink value tag. Hover or keyboard focus moves the highlight; leaving returns to `active`.
 */
export function HighlightBars({
  data,
  active,
  format,
  axis,
  height = 220,
  className,
}: {
  data: BarDatum[];
  active: number;
  format: (v: number) => string;
  axis: { ticks: number[]; format: (v: number) => string };
  height?: number;
  className?: string;
}) {
  const [hover, setHover] = useState<number | null>(null);
  if (data.length === 0) return null;
  const focus = hover ?? active;
  const max = Math.max(axis.ticks[axis.ticks.length - 1] ?? 0, 1);
  return (
    <div className={cn("flex gap-3", className)}>
      <div
        className="relative flex h-(--h) w-8 shrink-0 flex-col-reverse justify-between pb-7 text-right text-xs text-faint-foreground tabular"
        style={{ "--h": `${String(height)}px` } as CSSProperties}
      >
        {axis.ticks.map((t) => (
          <span key={t} className="-translate-y-1/2 leading-none first:translate-y-0">
            {axis.format(t)}
          </span>
        ))}
      </div>
      <div className="relative min-w-0 flex-1">
        <div
          className="absolute inset-x-0 top-0 h-(--plot) rounded-md bg-dot-field"
          style={{ "--plot": `${String(height - 28)}px` } as CSSProperties}
        />
        <div
          className="relative grid h-(--plot) grid-cols-n items-end gap-3 sm:gap-4"
          style={{ "--plot": `${String(height - 28)}px`, "--cols": data.length } as CSSProperties}
        >
          {data.map((d, i) => {
            const on = i === focus;
            const pct = Math.max(4, (d.value / max) * 100);
            const posClass =
              i === data.length - 1 ? "right-0" : i === 0 ? "left-0" : "left-1/2 -translate-x-1/2";
            const arrowPosClass =
              i === data.length - 1 ? "right-4" : i === 0 ? "left-4" : "left-1/2 -translate-x-1/2";
            return (
              <button
                key={d.label}
                type="button"
                aria-label={[`${d.label}: ${format(d.value)}`, d.hint].filter(Boolean).join(" ")}
                className="relative flex h-full cursor-default items-end justify-center rounded-md outline-none focus-visible:shadow-focus"
                onMouseEnter={() => setHover(i)}
                onMouseLeave={() => setHover(null)}
                onFocus={() => setHover(i)}
                onBlur={() => setHover(null)}
              >
                <motion.div
                  className="relative w-full max-w-14 overflow-hidden rounded-md"
                  initial={{ height: 0 }}
                  animate={{ height: `${String(pct)}%` }}
                  transition={{ duration: 0.7, delay: 0.05 + i * 0.05, ease: EASE }}
                >
                  <div className="absolute inset-0 bg-bar-rest transition-opacity duration-300" />
                  <div
                    className={cn(
                      "absolute inset-0 bg-bar-focus transition-opacity duration-300",
                      on ? "opacity-100" : "opacity-0",
                    )}
                  />
                </motion.div>
                <AnimatePresence>
                  {on && (
                    <motion.div
                      key={d.label}
                      aria-hidden
                      className={cn("pointer-events-none absolute bottom-(--lift) z-10", posClass)}
                      style={{ "--lift": `calc(${String(pct)}% + 10px)` } as CSSProperties}
                      initial={{ opacity: 0, y: 4, scale: 0.96 }}
                      animate={{ opacity: 1, y: 0, scale: 1 }}
                      exit={{ opacity: 0, y: 2, scale: 0.98 }}
                      transition={{ duration: 0.18, ease: EASE }}
                    >
                      <div className="relative rounded-sm bg-ink px-2 py-1 text-center whitespace-nowrap text-ink-foreground shadow-pop">
                        <div className="text-xs font-semibold tabular">{format(d.value)}</div>
                        {d.hint && <div className="text-xs opacity-60">{d.hint}</div>}
                        <span
                          className={cn(
                            "absolute -bottom-1 size-2 rotate-45 bg-ink",
                            arrowPosClass,
                          )}
                        />
                      </div>
                    </motion.div>
                  )}
                </AnimatePresence>
              </button>
            );
          })}
        </div>
        <div
          className="mt-2 grid grid-cols-n gap-3 sm:gap-4"
          style={{ "--cols": data.length } as CSSProperties}
        >
          {data.map((d, i) => (
            <span
              key={d.label}
              className={cn(
                "truncate text-center text-xs transition-colors",
                i === focus ? "font-medium text-foreground" : "text-faint-foreground",
              )}
            >
              {d.label}
            </span>
          ))}
        </div>
      </div>
    </div>
  );
}

import { useState } from "react";

import { cn } from "../lib/utils";

/**
 * Dot-matrix columns: each column is a stack of round dots, one dot per unit.
 * Pale dots fill the column's ceiling, solid dots show the value; hover or focus lifts a column and shows its figure.
 */
export function DotColumns({
  data,
  unit,
  rows = 10,
  format,
}: {
  data: { label: string; value: number }[];
  unit: number;
  rows?: number;
  format: (v: number) => string;
}) {
  const [focus, setFocus] = useState<number | null>(null);
  if (data.length === 0) return null;
  const safeUnit = unit > 0 ? unit : 1;
  const active = focus ?? data.length - 1;

  return (
    <div className="flex flex-1 flex-col gap-2 pt-9">
      <div
        className="flex min-h-40 flex-1 items-stretch justify-between gap-1"
        onMouseLeave={() => setFocus(null)}
      >
        {data.map((d, i) => {
          const filled = Math.min(rows, Math.round(d.value / safeUnit));
          const alignClass =
            i >= data.length - 2 ? "right-0" : i < 2 ? "left-0" : "left-1/2 -translate-x-1/2";
          return (
            <button
              key={d.label}
              type="button"
              onMouseEnter={() => setFocus(i)}
              onFocus={() => setFocus(i)}
              onBlur={() => setFocus(null)}
              aria-label={`${d.label}: ${format(d.value)}`}
              className="group relative flex flex-1 flex-col-reverse items-center justify-between gap-1 rounded-md outline-none focus-visible:ring-2 focus-visible:ring-ring"
            >
              {Array.from({ length: rows }, (_, r) => (
                <span
                  key={r}
                  className={cn(
                    "size-3 rounded-full transition-colors",
                    r < filled ? (i === active ? "bg-scale-5" : "bg-scale-3") : "bg-chart-bar",
                  )}
                />
              ))}
              {i === active && (
                <span
                  className={cn(
                    "absolute -top-8 rounded-md bg-ink px-2 py-1 text-xs font-semibold whitespace-nowrap text-ink-foreground tabular",
                    alignClass,
                  )}
                >
                  {format(d.value)}
                </span>
              )}
            </button>
          );
        })}
      </div>
      <div className="flex justify-between gap-1 text-xs text-faint-foreground">
        {data.map((d) => (
          <span key={d.label} className="flex-1 text-center">
            {d.label}
          </span>
        ))}
      </div>
    </div>
  );
}

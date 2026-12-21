import type { CSSProperties, ReactNode } from "react";

import { cn } from "../lib/utils";

export type PillRow = { label: string; value: number; tag: string; lead?: ReactNode };

/**
 * Pill progress rows: a pale capsule track, a filled capsule that carries its own tag and lead (avatars), the
 * percentage in a small chip at the end of the track. The first row is the lead and takes the brand fill.
 */
export function PillBars({ rows, max = 100 }: { rows: PillRow[]; max?: number }) {
  return (
    <ul className="@container flex flex-col gap-3.5">
      {rows.map((r, i) => (
        // Keep the label beside the track only when 4.5rem + 0.75rem gap + 7rem track can fit.
        <li
          key={r.label}
          className="grid grid-cols-1 items-center gap-x-3 gap-y-1.5 text-sm @[12.25rem]:grid-cols-label-bar"
        >
          <span className="min-w-0 wrap-anywhere text-muted-foreground">{r.label}</span>
          <div className="relative h-9 min-w-0 rounded-full bg-chart-bar">
            <div
              className={cn(
                "flex h-full w-(--w) max-w-full min-w-[min(100%,7rem)] items-center gap-2 rounded-full pr-3 pl-1.5",
                i === 0
                  ? "bg-primary-layered text-primary-foreground shadow-primary"
                  : "bg-primary-soft text-primary-ink",
              )}
              style={{ "--w": `${(r.value / max) * 100}%` } as CSSProperties}
            >
              {r.lead}
              <span className="truncate font-medium">{r.tag}</span>
            </div>
            <span className="absolute top-1/2 right-1.5 grid h-6 -translate-y-1/2 place-items-center rounded-full bg-card px-2 text-xs font-medium tabular shadow-control">
              {r.value}%
            </span>
          </div>
        </li>
      ))}
    </ul>
  );
}

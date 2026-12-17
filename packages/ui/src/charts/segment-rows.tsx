import { type CSSProperties, useState } from "react";

import { cn } from "../lib/utils";
import { type ChartTone, TONE_BG } from "./use-chart-colors";

export type SegmentRow = { label: string; parts: { name: string; value: number }[] };

const TONES: ChartTone[] = ["ink", "blue", "teal", "pale", "amber", "warm"];
const ON_DARK = new Set<ChartTone>(["ink", "blue"]);

/**
 * Horizontal stacked rows for categories with a known split (e.g. students per grade, by rombel).
 */
export function SegmentRows({ rows, unit }: { rows: SegmentRow[]; unit: string }) {
  const [hover, setHover] = useState<string | null>(null);
  const totals = rows.map((r) => r.parts.reduce((s, p) => s + p.value, 0));
  const max = Math.max(...totals, 1);
  const names = rows[0]?.parts.map((p) => p.name) ?? [];

  return (
    <div className="flex flex-col gap-4">
      <ul className="flex flex-col gap-3">
        {rows.map((r, i) => {
          const rowTotal = totals[i] ?? 0;
          return (
            <li key={r.label} className="grid grid-cols-label-bar-value items-center gap-3 text-sm">
              <span className="text-muted-foreground">{r.label}</span>
              <div
                className="flex h-8 w-(--w) gap-1"
                style={{ "--w": `${String((rowTotal / max) * 100)}%` } as CSSProperties}
              >
                {r.parts.map((p, j) => {
                  const tone = TONES[j % TONES.length] ?? "blue";
                  const id = `${r.label}-${p.name}`;
                  return (
                    <span
                      key={p.name}
                      onMouseEnter={() => setHover(id)}
                      onMouseLeave={() => setHover(null)}
                      title={`${r.label} ${p.name}: ${String(p.value)} ${unit}`}
                      className={cn(
                        "relative grid flex-(--f) place-items-center rounded-md text-xs font-medium tabular transition-opacity first:rounded-l-lg last:rounded-r-lg",
                        TONE_BG[tone],
                        ON_DARK.has(tone) ? "text-primary-foreground" : "text-foreground",
                        hover && hover !== id && "opacity-55",
                      )}
                      style={{ "--f": p.value } as CSSProperties}
                    >
                      {p.value}
                    </span>
                  );
                })}
              </div>
              <span className="text-right font-semibold tabular">{rowTotal}</span>
            </li>
          );
        })}
      </ul>
      <div className="flex flex-wrap gap-2 pl-21 text-sm">
        {names.map((n, j) => {
          const tone = TONES[j % TONES.length] ?? "blue";
          return (
            <span key={n} className="flex h-8 items-center gap-2 rounded-lg px-2.5 ring-hairline">
              <span className={cn("size-2.5 rounded-full", TONE_BG[tone])} />
              <span className="text-muted-foreground">Rombel {n}</span>
            </span>
          );
        })}
      </div>
    </div>
  );
}

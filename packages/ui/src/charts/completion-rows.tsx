import * as motion from "motion/react-m";

import { EASE } from "../lib/motion";
import { cn } from "../lib/utils";

export type CompletionRow = {
  label: string;
  sub?: string;
  done: number;
  late?: number;
  total: number;
};

const DEFAULT_NAMES: [string, string, string] = ["Tepat waktu", "Terlambat", "Belum"];

/**
 * Completion per group against its own target (submissions per class, attendance per grade).
 * Steps through lightness: solid primary, hatched primary, empty track, so it reads in black and white.
 */
export function CompletionRows({
  rows,
  names = DEFAULT_NAMES,
  unit = "murid",
}: {
  rows: CompletionRow[];
  names?: [string, string, string];
  unit?: string;
}) {
  const sum = (k: "done" | "late" | "total") => rows.reduce((s, r) => s + (r[k] ?? 0), 0);
  const legend = [
    { name: names[0], value: sum("done"), swatch: "bg-primary" },
    { name: names[1], value: sum("late"), swatch: "bg-hatch-primary" },
    {
      name: names[2],
      value: Math.max(0, sum("total") - sum("done") - sum("late")),
      swatch: "bg-chart-bar ring-1 ring-inset ring-border",
    },
  ].filter((l) => l.name !== names[1] || l.value > 0);

  return (
    <div className="flex flex-col gap-5">
      <ul className="flex flex-col gap-4">
        {rows.map((r, i) => {
          const late = r.late ?? 0;
          const total = r.total > 0 ? r.total : 1;
          const pct = Math.round(((r.done + late) / total) * 100);
          const summary = `${r.label}: ${String(r.done)} ${names[0].toLowerCase()}${late ? `, ${String(late)} ${names[1].toLowerCase()}` : ""}, ${String(Math.max(0, r.total - r.done - late))} ${names[2].toLowerCase()}`;
          return (
            <li
              key={r.label}
              className="grid grid-cols-meter items-center gap-x-4 gap-y-1 text-sm @lg:grid-cols-meter-wide"
            >
              <span className="flex flex-col">
                <span className="font-semibold">{r.label}</span>
                {r.sub && <span className="truncate text-xs text-faint-foreground">{r.sub}</span>}
              </span>
              <div className="relative flex h-3 overflow-hidden rounded-full bg-chart-bar">
                <span className="sr-only">{summary}</span>
                <motion.span
                  className="h-full bg-primary"
                  initial={{ width: 0 }}
                  animate={{ width: `${String(Math.min(100, (r.done / total) * 100))}%` }}
                  transition={{ duration: 0.8, delay: i * 0.06, ease: EASE }}
                />
                {late > 0 && (
                  <motion.span
                    className="h-full border-l-2 border-card bg-hatch-primary"
                    initial={{ width: 0 }}
                    animate={{ width: `${String(Math.min(100, (late / total) * 100))}%` }}
                    transition={{ duration: 0.8, delay: 0.2 + i * 0.06, ease: EASE }}
                  />
                )}
              </div>
              <span className="flex items-baseline justify-end gap-2 tabular">
                <span className="font-semibold">
                  {r.done + late}
                  <span className="font-normal text-faint-foreground"> / {r.total}</span>
                </span>
                <span
                  className={cn(
                    "w-10 text-right text-xs",
                    pct < 80 ? "font-semibold text-warning-ink" : "text-muted-foreground",
                  )}
                >
                  {pct}%
                </span>
              </span>
            </li>
          );
        })}
      </ul>
      <div className="flex flex-wrap items-center gap-x-5 gap-y-2 border-t border-border/70 pt-4 text-sm">
        {legend.map((l) => (
          <span key={l.name} className="flex items-center gap-2">
            <span aria-hidden className={cn("h-2.5 w-4 rounded-full", l.swatch)} />
            <span className="text-muted-foreground">{l.name}</span>
            <span className="font-semibold tabular">{l.value}</span>
          </span>
        ))}
        <span className="ml-auto text-xs text-faint-foreground">dalam {unit}</span>
      </div>
    </div>
  );
}

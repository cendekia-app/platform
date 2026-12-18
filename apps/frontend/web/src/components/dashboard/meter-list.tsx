import { Progress } from "@cendekia/ui/components/progress";
import type { ReactNode } from "react";

export type MeterRow = {
  label: string;
  value: number;
  reading: ReactNode;
  tone?: "primary" | "warning";
};

/**
 * Labelled bars with the reading on the right; the reading is the figure, the bar only shows its share. Bars are
 * brand blue unless a row passes a tone (warning for a shortfall), so a composition never looks like a list of
 * problems.
 */
export function MeterList({ rows }: { rows: MeterRow[] }) {
  return (
    <ul className="flex flex-col gap-3.5">
      {rows.map((r) => (
        <li key={r.label} className="flex items-center gap-3">
          <div className="min-w-0 flex-1">
            <div className="mb-1.5 flex items-baseline justify-between gap-3 text-sm">
              <span className="truncate">{r.label}</span>
              <span className="shrink-0 font-medium tabular">{r.reading}</span>
            </div>
            <Progress value={r.value} tone={r.tone ?? "primary"} size="sm" aria-label={r.label} />
          </div>
        </li>
      ))}
    </ul>
  );
}

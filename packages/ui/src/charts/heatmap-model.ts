export type HeatmapRow = { name: string; data: { x: string; y: number }[] };

/** Number of shade steps; the heatmap draws one class per step. */
export const STEPS = 5;

/**
 * Fixed bands of the data range, so the same shade means the same amount across rows: `step` maps a value to
 * 0..STEPS-1, and a flat series sits on the darkest step.
 */
export function heatScale(series: HeatmapRow[]) {
  const values = series.flatMap((s) => s.data.map((d) => d.y));
  const min = values.length ? Math.min(...values) : 0;
  const max = values.length ? Math.max(...values) : 0;
  const step = (v: number) =>
    max === min ? STEPS - 1 : Math.min(STEPS - 1, Math.floor(((v - min) / (max - min)) * STEPS));
  return { min, max, step };
}

/** Row height that fits every row in `height` (less the axis and legend), between 28 and 44 px. */
export const heatRowHeight = (height: number, rows: number) =>
  Math.max(28, Math.min(44, Math.floor((height - 56) / Math.max(1, rows))));

/**
 * The columns every row is drawn against: the widest row's periods, with any period only a shorter row has inserted
 * after the period it follows there. A row then places each value under its own period, never by position.
 */
export function heatColumns(series: HeatmapRow[]): string[] {
  const widest = series.reduce<HeatmapRow["data"]>(
    (w, row) => (row.data.length > w.length ? row.data : w),
    [],
  );
  const columns = widest.map((d) => d.x);
  for (const row of series)
    row.data.forEach((d, i) => {
      if (columns.includes(d.x)) return;
      const before = row.data[i - 1]?.x;
      columns.splice(before === undefined ? 0 : columns.indexOf(before) + 1, 0, d.x);
    });
  return columns;
}

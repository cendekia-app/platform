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

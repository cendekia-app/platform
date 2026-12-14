/**
 * A round tick step and aligned bounds for a value domain so axes read 40, 50, 60 rather than 35, 46, 57.
 * Picks the smallest step from 1, 2, 2.5 and 5 times a power of ten that gives at most `maxIntervals` intervals.
 */
export function niceScale([lo, hi]: [number, number], maxIntervals = 8) {
  const pad = lo === hi ? Math.max(Math.abs(lo) * 0.1, 1) : 0;
  const low = lo - pad;
  const high = hi + pad;
  const span = Math.max(high - low, 1e-9);
  const pow = 10 ** Math.floor(Math.log10(span / maxIntervals));
  const step =
    [1, 2, 2.5, 5, 10].map((m) => m * pow).find((s) => span / s <= maxIntervals) ?? 10 * pow;
  const min = Math.floor(low / step) * step;
  const max = Math.ceil(high / step) * step;
  const ticks: number[] = [];
  for (let v = min; v <= max + step / 1e6; v += step) {
    ticks.push(Math.round(v * 1e6) / 1e6);
  }
  return { min, max, step, ticks, intervals: Math.round((max - min) / step) };
}

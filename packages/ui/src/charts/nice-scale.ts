const MULTIPLES = [1, 2, 2.5, 5, 10, 20, 25, 50, 100];

/**
 * A round tick step and aligned bounds for a value domain so axes read 40, 50, 60 rather than 35, 46, 57.
 * Picks the smallest step from 1, 2, 2.5 and 5 times a power of ten whose aligned bounds span at most
 * `maxIntervals` intervals (two at least: a domain that straddles a tick always needs two).
 */
export function niceScale([lo, hi]: [number, number], maxIntervals = 8) {
  const pad = lo === hi ? Math.max(Math.abs(lo) * 0.1, 1) : 0;
  const low = lo - pad;
  const high = hi + pad;
  // A span below what doubles can tell apart at this magnitude would give a step that adding cannot advance.
  const span = Math.max(high - low, Math.max(Math.abs(low), Math.abs(high)) * 1e-9, 1e-9);
  const pow = 10 ** Math.floor(Math.log10(span / maxIntervals));
  // Alignment can add an interval at each end, so the limit is checked on the aligned bounds, not on the span.
  const fit = (step: number) => {
    const start = Math.floor(low / step);
    return { step, start, intervals: Math.ceil(high / step) - start };
  };
  const scales = MULTIPLES.map((m) => fit(m * pow));
  const { step, start, intervals } =
    scales.find((s) => s.intervals <= maxIntervals) ?? scales[scales.length - 1]!;
  // Rounding to the step's own precision keeps ticks distinct however small the step, and free of float noise.
  const digits = Math.min(Math.max(2 - Math.floor(Math.log10(step)), 0), 20);
  const at = (i: number) => Number(((start + i) * step).toFixed(digits));
  // Ticks come from a bounded count, so rounding can never keep the loop going.
  const ticks = Array.from({ length: intervals + 1 }, (_, i) => at(i));
  return { min: at(0), max: at(intervals), step, ticks, intervals };
}

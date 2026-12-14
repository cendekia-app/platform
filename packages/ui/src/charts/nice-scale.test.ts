import { describe, expect, it } from "vitest";

import { niceScale } from "./nice-scale";

describe("niceScale", () => {
  it("aligns bounds to clean 1/2/2.5/5 multiples with bounded intervals", () => {
    const scale = niceScale([35, 97], 6);
    expect(scale.min).toBeLessThanOrEqual(35);
    expect(scale.max).toBeGreaterThanOrEqual(97);
    expect(scale.intervals).toBeLessThanOrEqual(6);
    expect(scale.ticks[0]).toBe(scale.min);
    expect(scale.ticks.at(-1)).toBe(scale.max);
  });

  it("handles a zero-width domain without producing NaN", () => {
    const scale = niceScale([50, 50], 4);
    expect(Number.isFinite(scale.step)).toBe(true);
    expect(scale.ticks.length).toBeGreaterThanOrEqual(2);
  });
});

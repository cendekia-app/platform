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

  it("stays bounded when the span is below what the magnitude can represent", () => {
    const scale = niceScale([1e7, 1e7 + 2e-9], 4);
    expect(scale.min + scale.step).toBeGreaterThan(scale.min);
    expect(scale.intervals).toBeLessThanOrEqual(6);
    expect(scale.ticks).toHaveLength(scale.intervals + 1);
  });

  it("keeps the interval limit after aligning the bounds", () => {
    const scale = niceScale([1, 13], 6);
    expect(scale.min).toBeLessThanOrEqual(1);
    expect(scale.max).toBeGreaterThanOrEqual(13);
    expect(scale.intervals).toBeLessThanOrEqual(6);
    expect(niceScale([1, 17]).intervals).toBeLessThanOrEqual(8);
  });

  it("keeps ticks distinct when the step is below six decimal places", () => {
    const scale = niceScale([0, 1e-7], 6);
    expect(new Set(scale.ticks).size).toBe(scale.ticks.length);
    expect(scale.ticks[0]).toBe(0);
    expect(scale.ticks.at(-1)).toBeGreaterThanOrEqual(1e-7);
  });
});

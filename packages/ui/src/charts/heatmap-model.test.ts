import { describe, expect, it } from "vitest";

import { heatColumns, heatRowHeight, heatScale, STEPS } from "./heatmap-model";

const row = (name: string, ys: number[]) => ({
  name,
  data: ys.map((y, i) => ({ x: String(i + 1), y })),
});

describe("heatScale", () => {
  it("puts the lowest value on the first step and the highest on the last", () => {
    const { min, max, step } = heatScale([row("Kelas 1", [90, 95]), row("Kelas 2", [100, 92.5])]);
    expect([min, max]).toEqual([90, 100]);
    expect(step(90)).toBe(0);
    expect(step(100)).toBe(STEPS - 1);
    expect(step(95)).toBe(2);
  });

  it("uses one step for a flat series and survives no data", () => {
    expect(heatScale([row("A", [97, 97])]).step(97)).toBe(STEPS - 1);
    expect(heatScale([]).min).toBe(0);
  });
});

describe("heatRowHeight", () => {
  it("keeps rows between 28 and 44 px", () => {
    expect(heatRowHeight(250, 6)).toBe(32);
    expect(heatRowHeight(250, 1)).toBe(44);
    expect(heatRowHeight(250, 20)).toBe(28);
  });
});

const rowOf = (name: string, xs: string[]) => ({ name, data: xs.map((x) => ({ x, y: 1 })) });

describe("heatColumns", () => {
  it("keeps the widest row's periods and slots in one only a shorter row has", () => {
    expect(heatColumns([rowOf("A", ["Jan", "Feb", "Apr"]), rowOf("B", ["Feb", "Mar"])])).toEqual([
      "Jan",
      "Feb",
      "Mar",
      "Apr",
    ]);
  });

  it("returns nothing for no rows", () => {
    expect(heatColumns([])).toEqual([]);
  });
});

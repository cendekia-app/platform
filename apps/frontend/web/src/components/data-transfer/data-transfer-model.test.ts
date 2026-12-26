import { describe, expect, it } from "vitest";

import { previewImport } from "./data-transfer-model";

describe("previewImport", () => {
  it("returns deterministic counts and sorted error rows for the same inputs", () => {
    const first = previewImport("murid.csv", 12_400, 6);
    const second = previewImport("murid.csv", 12_400, 6);

    expect(first).toEqual(second);
    expect(first.added).toBeGreaterThanOrEqual(0);
    expect(first.updated).toBeGreaterThanOrEqual(0);
    expect(first.added + first.updated + first.failed).toBeGreaterThanOrEqual(40);
    expect(first.errors).toHaveLength(first.failed);
    const rowNumbers = first.errors.map((e) => e.row);
    expect(rowNumbers).toEqual(rowNumbers.toSorted((a, b) => a - b));
    expect(new Set(rowNumbers).size).toBe(rowNumbers.length);
  });

  it("clamps negative sizes and column counts safely", () => {
    const res = previewImport("", -100, -5);
    expect(res.errors).toHaveLength(res.failed);
    for (const err of res.errors) {
      expect(err.row).toBeGreaterThanOrEqual(2);
      expect(err.column.length).toBeGreaterThan(0);
    }
  });
});

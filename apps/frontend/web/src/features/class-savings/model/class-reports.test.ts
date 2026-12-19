import { expect, it } from "vitest";

import { historyTotals } from "./class-reports";

it("sums handovers and resolved differences and rounds half rupiah up", () => {
  expect(
    historyTotals([
      { amount: 20000, difference: 5000 },
      { amount: 10001, difference: 0 },
    ]),
  ).toEqual({ total: 30001, average: 15001, difference: 5000, differenceCount: 1 });
  expect(historyTotals([])).toEqual({ total: 0, average: 0, difference: 0, differenceCount: 0 });
});

it("rejects unsafe totals instead of rounding the report", () => {
  const high = { amount: Number.MAX_SAFE_INTEGER, difference: 0 };
  expect(() => historyTotals([high, high])).toThrow(RangeError);
  expect(() => historyTotals([{ amount: 0, difference: 1.5 }])).toThrow(RangeError);
});

import { expect, it } from "vitest";

import { sumRupiah } from "./rupiah";

it("keeps integer totals exact even when an intermediate sum exceeds the number range", () => {
  const max = Number.MAX_SAFE_INTEGER;
  expect(sumRupiah([max, 2, -2])).toBe(max);
  expect(sumRupiah([])).toBe(0);
  expect(() => sumRupiah([max, 1])).toThrow(RangeError);
  expect(() => sumRupiah([1.5])).toThrow(RangeError);
  expect(() => sumRupiah([Number.NaN])).toThrow(RangeError);
});

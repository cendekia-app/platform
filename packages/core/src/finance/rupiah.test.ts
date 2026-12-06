import { describe, expect, it } from "vitest";

import { isRupiah, parseRupiah } from "./rupiah";

describe("isRupiah", () => {
  it("accepts only whole amounts of zero or more", () => {
    expect(isRupiah(0)).toBe(true);
    expect(isRupiah(5000)).toBe(true);
    for (const bad of [-1, 0.5, Number.NaN, Number.MAX_SAFE_INTEGER + 1])
      expect(isRupiah(bad)).toBe(false);
  });
});

describe("parseRupiah", () => {
  it.each([
    ["1250000", 1_250_000],
    ["1.250.000", 1_250_000],
    ["Rp 1.250.000", 1_250_000],
    ["rp5.000", 5000],
    [" 0 ", 0],
  ])("reads %j", (input, want) => {
    expect(parseRupiah(input)).toBe(want);
  });
  it.each(["", "1.250,50", "-5000", "12.34", "1,000", "lima ribu", "1.2345"])(
    "refuses %j",
    (input) => {
      expect(parseRupiah(input)).toBeNull();
    },
  );
});

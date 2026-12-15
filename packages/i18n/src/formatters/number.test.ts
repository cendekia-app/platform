import { describe, expect, it } from "vitest";

import { formatCompact, formatNumber } from "./number";

it("writes numbers with dots and a decimal comma", () => {
  expect(formatNumber(1_250_000)).toBe("1.250.000");
  expect(formatNumber(12.5)).toBe("12,5");
});

describe("formatCompact", () => {
  it.each([
    [0, "0"],
    [950, "950"],
    [999, "999"],
    [1000, "1 rb"],
    [1050, "1,1 rb"],
    [750_000, "750 rb"],
    [999_949, "999,9 rb"],
    [999_950, "1 jt"],
    [2_865_000, "2,9 jt"],
    [186_935_000, "186,9 jt"],
    [2_400_000_000, "2,4 M"],
    [3_500_000_000_000, "3,5 T"],
    [-240_000, "−240 rb"],
    [-0, "0"],
    [-1, "−1"],
    [12.5, "12,5"],
    [186_935_000n, "186,9 jt"],
    [-3_500_000_000_000n, "−3,5 T"],
  ])("%s → %s", (n, want) => {
    expect(formatCompact(n)).toBe(want);
  });

  it("joins figure and unit with a non-breaking space, never a plain one", () => {
    expect(formatCompact(750_000)).not.toContain(" ");
  });
});

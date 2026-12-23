import { describe, expect, it } from "vitest";

import { formatRupiah, formatRupiahCompact } from "./currency";

describe("formatRupiah", () => {
  it("matches the backend's Rupiah.String", () => {
    expect(formatRupiah(0)).toBe("Rp 0");
    expect(formatRupiah(999)).toBe("Rp 999");
    expect(formatRupiah(1000)).toBe("Rp 1.000");
    expect(formatRupiah(1_250_000)).toBe("Rp 1.250.000");
    expect(formatRupiah(-5000)).toBe("-Rp 5.000");
  });
  it("refuses fractions", () => {
    expect(() => formatRupiah(0.5)).toThrow(RangeError);
  });
});

describe("formatRupiahCompact", () => {
  it.each([
    [0, "Rp 0"],
    [950, "Rp 950"],
    [750_000, "Rp 750 rb"],
    [999_950, "Rp 1 jt"],
    [186_935_000, "Rp 186,9 jt"],
    [2_400_000_000, "Rp 2,4 M"],
    [3_500_000_000_000, "Rp 3,5 T"],
    [-240_000, "−Rp 240 rb"],
    [-0, "Rp 0"],
    [12_345_678_901_234_567_890n, "Rp 12.345.678,9 T"],
    [-186_935_000n, "−Rp 186,9 jt"],
  ])("%s → %s", (amount, want) => {
    expect(formatRupiahCompact(amount)).toBe(want);
  });

  it("keeps the whole figure on one line", () => {
    expect(formatRupiahCompact(186_935_000)).not.toContain(" ");
  });

  it.each([0.5, Number.NaN, Number.POSITIVE_INFINITY, 2 ** 53])(
    "refuses %s as a rupiah amount",
    (amount) => {
      expect(() => formatRupiahCompact(amount)).toThrow(RangeError);
    },
  );
});

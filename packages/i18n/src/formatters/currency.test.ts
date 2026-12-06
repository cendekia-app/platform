import { describe, expect, it } from "vitest";

import { formatRupiah } from "./currency";

describe("formatRupiah", () => {
  it("matches the backend's Rupiah.String", () => {
    expect(formatRupiah(0)).toBe("Rp0");
    expect(formatRupiah(999)).toBe("Rp999");
    expect(formatRupiah(1000)).toBe("Rp1.000");
    expect(formatRupiah(1_250_000)).toBe("Rp1.250.000");
    expect(formatRupiah(-5000)).toBe("-Rp5.000");
  });
  it("refuses fractions", () => {
    expect(() => formatRupiah(0.5)).toThrow(RangeError);
  });
});

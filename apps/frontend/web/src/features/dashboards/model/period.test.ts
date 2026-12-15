import { describe, expect, it } from "vitest";

import { firstName, greetingFor, periodLabel, pickRangeDay, validRange } from "./period";

describe("periodLabel", () => {
  it("names a preset and a custom range", () => {
    expect(periodLabel({ key: "30d", compare: true })).toBe("30 hari terakhir");
    expect(
      periodLabel({ key: "custom", from: "2026-11-03", to: "2026-12-09", compare: false }),
    ).toBe("3 Nov – 9 Des 2026");
    expect(
      periodLabel({ key: "custom", from: "2025-12-29", to: "2026-01-04", compare: false }),
    ).toBe("29 Des 2025 – 4 Jan 2026");
    expect(periodLabel({ key: "custom", compare: false })).toBe("Rentang khusus");
  });
});

describe("custom range", () => {
  it("is valid only with both ends in order", () => {
    expect(validRange("2026-12-01", "2026-12-09")).toBe(true);
    expect(validRange("2026-12-09", "2026-12-01")).toBe(false);
    expect(validRange("2026-12-01", "")).toBe(false);
  });

  it("starts over on the first pick and orders the second", () => {
    expect(pickRangeDay("", "", "2026-12-05")).toEqual({ from: "2026-12-05", to: "" });
    expect(pickRangeDay("2026-12-05", "", "2026-12-01")).toEqual({
      from: "2026-12-01",
      to: "2026-12-05",
    });
    expect(pickRangeDay("2026-12-05", "", "2026-12-09")).toEqual({
      from: "2026-12-05",
      to: "2026-12-09",
    });
    expect(pickRangeDay("2026-12-01", "2026-12-05", "2026-12-20")).toEqual({
      from: "2026-12-20",
      to: "",
    });
  });
});

describe("greeting", () => {
  it("follows the hour and greets by first name", () => {
    expect(greetingFor(7, firstName("Hj. Siti Aminah"))).toBe("Selamat pagi, Siti");
    expect(greetingFor(12, "Siti")).toBe("Selamat siang, Siti");
    expect(greetingFor(16, "Siti")).toBe("Selamat sore, Siti");
    expect(greetingFor(20, "Siti")).toBe("Selamat malam, Siti");
  });
});

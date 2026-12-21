import { describe, expect, it } from "vitest";

import type { PeriodKey } from "./period";
import { resolvePeriodRange, validateCustomRange } from "./period-range";

describe("resolvePeriodRange", () => {
  it.each(["semester", "year"] as const)(
    "rejects a 367-day %s before expanding daily points",
    (key) => {
      const to = "2025-01-01";
      expect(
        resolvePeriodRange({ key, compare: true }, to, {
          [key]: { from: "2024-01-01", to },
        }),
      ).toBeNull();
    },
  );

  it.each([
    ["today", "2026-12-02", "2026-12-01", "2026-12-01"],
    ["7d", "2026-11-26", "2026-11-19", "2026-11-25"],
    ["30d", "2026-11-03", "2026-10-04", "2026-11-02"],
    ["month", "2026-12-01", "2026-11-29", "2026-11-30"],
  ] as const)(
    "resolves %s to date-to-date bounds and an adjacent comparison",
    (key, from, priorFrom, priorTo) => {
      expect(resolvePeriodRange({ key, compare: true }, "2026-12-02")).toEqual({
        current: { from, to: "2026-12-02" },
        prior: { from: priorFrom, to: priorTo },
      });
    },
  );

  it("accepts a prior custom range across a leap day without shifting the civil dates", () => {
    expect(
      resolvePeriodRange(
        { key: "custom", from: "2028-02-28", to: "2028-03-01", compare: true },
        "2028-06-02",
      ),
    ).toEqual({
      current: { from: "2028-02-28", to: "2028-03-01" },
      prior: { from: "2028-02-25", to: "2028-02-27" },
    });
  });

  it("uses inclusive dates across a daylight-saving transition and omits disabled comparison", () => {
    expect(resolvePeriodRange({ key: "7d", compare: false }, "2026-03-10")).toEqual({
      current: { from: "2026-03-04", to: "2026-03-10" },
      prior: null,
    });
  });

  it.each([
    [undefined, "2026-12-01"],
    ["2026-12-01", undefined],
    ["2026-12-01", "2026-11-30"],
    ["2026-11-30", "2026-12-03"],
    ["2026-11-31", "2026-12-02"],
    ["2026-1-03", "2026-12-01"],
  ])("rejects an incomplete, reversed, future or invalid custom date (%s to %s)", (from, to) => {
    expect(resolvePeriodRange({ key: "custom", from, to, compare: true }, "2026-12-02")).toBeNull();
  });

  it("accepts one day and exactly 366 inclusive leap-year days but rejects 367 before comparison", () => {
    const one = { key: "custom", from: "2024-01-01", to: "2024-01-01", compare: true } as const;
    expect(resolvePeriodRange(one, "2025-01-02")).toEqual({
      current: { from: "2024-01-01", to: "2024-01-01" },
      prior: { from: "2023-12-31", to: "2023-12-31" },
    });
    const leap = { ...one, to: "2024-12-31" };
    expect(resolvePeriodRange(leap, "2025-01-02")).toEqual({
      current: { from: "2024-01-01", to: "2024-12-31" },
      prior: { from: "2022-12-31", to: "2023-12-31" },
    });
    const tooLong = { ...one, to: "2025-01-01" };
    expect(resolvePeriodRange(tooLong, "2025-01-02")).toBeNull();
    expect(resolvePeriodRange({ ...tooLong, compare: false }, "2025-01-02")).toBeNull();
  });

  it("keeps civil dates in years 0–99 rather than comparing with the twentieth century", () => {
    const range = { key: "custom", from: "0099-12-30", to: "0100-01-01", compare: true } as const;
    expect(resolvePeriodRange(range, "2025-01-02")).toEqual({
      current: { from: "0099-12-30", to: "0100-01-01" },
      prior: { from: "0099-12-27", to: "0099-12-29" },
    });
  });

  it("distinguishes incomplete, malformed, and too-long drafts", () => {
    expect(validateCustomRange("2024-01-01", undefined, "2025-01-02").error).toBe("incomplete");
    expect(validateCustomRange("2024-02-30", "2024-03-01", "2025-01-02").error).toBe("invalid");
    expect(validateCustomRange("2024-01-01", "2025-01-01", "2025-01-02").error).toBe("too-long");
    expect(validateCustomRange("2024-01-01", "2024-12-31", "2025-01-02")).toMatchObject({
      error: null,
      days: 366,
    });
  });

  it("rejects an invalid clock date instead of silently shifting it", () => {
    expect(resolvePeriodRange({ key: "today", compare: true }, "2026-02-29")).toBeNull();
  });

  it.each(["semester", "year"] satisfies PeriodKey[])(
    "does not infer the academic calendar for %s",
    (key) => {
      expect(resolvePeriodRange({ key, compare: false }, "2027-02-03")).toBeNull();
    },
  );

  it("uses the caller's academic calendar and stops at the supplied day", () => {
    const academic = {
      semester: { from: "2027-01-12", to: "2027-06-30" },
      year: { from: "2026-07-13", to: "2027-06-30" },
    };
    expect(resolvePeriodRange({ key: "semester", compare: false }, "2027-02-03", academic)).toEqual(
      {
        current: { from: "2027-01-12", to: "2027-02-03" },
        prior: null,
      },
    );
    expect(resolvePeriodRange({ key: "year", compare: false }, "2027-02-03", academic)).toEqual({
      current: { from: "2026-07-13", to: "2027-02-03" },
      prior: null,
    });
    expect(resolvePeriodRange({ key: "year", compare: false }, "2027-07-01", academic)).toBeNull();
  });
});

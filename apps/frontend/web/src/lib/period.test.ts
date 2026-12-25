import { expect, it } from "vitest";

import { presetPeriod, validPeriod } from "./period";
it("accepts 366 inclusive days and refuses reversed, future, empty and longer ranges", () => {
  const today = "2024-12-31";
  for (const [from, to, ok] of [
    ["2024-01-01", today, true],
    [today, today, true],
    ["2023-12-31", today, false],
    [today, "2025-01-01", false],
    [today, "2024-01-01", false],
    ["", today, false],
  ] as const)
    expect(validPeriod({ from, to }, today)).toBe(ok);
});

it("names the dates of each preset, across a year boundary", () => {
  expect(presetPeriod("month", "2027-01-08")).toEqual({ from: "2027-01-01", to: "2027-01-08" });
  expect(presetPeriod("last_month", "2027-01-08")).toEqual({
    from: "2026-12-01",
    to: "2026-12-31",
  });
  expect(presetPeriod("last_month", "2028-03-31")).toEqual({
    from: "2028-02-01",
    to: "2028-02-29",
  });
  expect(presetPeriod("school_year", "2027-01-08")).toEqual({
    from: "2026-07-01",
    to: "2027-01-08",
  });
  expect(presetPeriod("school_year", "2027-07-01")).toEqual({
    from: "2027-07-01",
    to: "2027-07-01",
  });
});

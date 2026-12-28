import { describe, expect, test } from "vitest";

import { bookYearOf, bookYears, monthDays, monthsOfYear, monthToClose, yearName } from "./months";

const july = { firstMonth: 7, since: "2026-10-01" };

describe("the year of the books", () => {
  test("starts in July or follows the calendar", () => {
    expect(bookYearOf(july, "2027-06-30")).toBe(2026);
    expect(bookYearOf(july, "2027-07-01")).toBe(2027);
    expect(yearName(july, 2026)).toBe("2026/2027");
    expect(yearName({ firstMonth: 1, since: "2026-10-01" }, 2026)).toBe("2026");
  });
  test("offers every year since the books opened, the latest first", () =>
    expect(bookYears(july, "2028-01-10")).toEqual([2027, 2026]));
  test("leaves out months before the books opened", () => {
    expect(monthsOfYear(july, 2026)).toHaveLength(9);
    expect(monthsOfYear(july, 2026)[0]).toBe("2026-10");
    expect(monthsOfYear(july, 2027)).toHaveLength(12);
  });
});

test("a month ends on its own last day", () => {
  expect(monthDays("2028-02")).toEqual({ from: "2028-02-01", to: "2028-02-29" });
  expect(monthDays("2026-12").to).toBe("2026-12-31");
});

test("a month closes only after it ended", () => {
  const calendar = { ...july, nextClose: "2026-10-31", reopenReason: "", version: 1 };
  expect(monthToClose(calendar, "2026-10-31")).toBeUndefined();
  expect(monthToClose(calendar, "2026-11-01")).toBe("2026-10-31");
});

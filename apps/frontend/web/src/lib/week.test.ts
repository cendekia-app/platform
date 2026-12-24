import { describe, expect, it } from "vitest";

import { addDays, isSchoolDay, mondayOf, validDay } from "./week";

describe("a week", () => {
  it.each([
    ["2026-12-21", "2026-12-21"],
    ["2026-12-24", "2026-12-21"],
    ["2026-12-27", "2026-12-21"],
    ["2027-01-01", "2026-12-28"],
  ])("of %s starts on %s", (day, monday) => expect(mondayOf(day)).toBe(monday));

  it("counts days over the end of a year", () =>
    expect(addDays("2026-12-28", 7)).toBe("2027-01-04"));

  it("takes only real days from the address", () => {
    expect(validDay("2026-12-24")).toBe(true);
    for (const text of [null, "", "besok", "2026-13-01"]) expect(validDay(text)).toBe(false);
  });

  it("is open every day until the calendar is confirmed", () => {
    const schoolDays = ["2026-12-21"];
    expect(isSchoolDay({ calendarConfirmed: false, schoolDays }, "2026-12-22")).toBe(true);
    expect(isSchoolDay({ calendarConfirmed: true, schoolDays }, "2026-12-22")).toBe(false);
  });
});

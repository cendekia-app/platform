import { describe, expect, it } from "vitest";

import {
  longDate,
  monthNames,
  monthGrid,
  shift,
  typedDate,
  weekdayNames,
  weekday,
} from "./calendar";

describe("calendar dates", () => {
  it("names months and weekdays in Indonesian, Monday first", () => {
    expect([monthNames()[0], monthNames()[11]]).toEqual(["Januari", "Desember"]);
    expect([weekdayNames()[0], weekdayNames()[6]]).toEqual(["Sen", "Min"]);
  });

  it("starts a month grid on Monday and fills six weeks", () => {
    const grid = monthGrid(2026, 11);
    expect(grid).toHaveLength(42);
    expect(grid[0]).toEqual({ date: "2026-11-30", inMonth: false });
    expect(grid[1]).toEqual({ date: "2026-12-01", inMonth: true });
  });

  it("moves by days across months and keeps the day on a month move when it can", () => {
    expect(shift("2026-12-31", { days: 1 })).toBe("2027-01-01");
    expect(shift("2026-01-31", { months: 1 })).toBe("2026-02-28");
    expect(shift("2026-03-15", { months: -1 })).toBe("2026-02-15");
  });

  it("names weekdays from Monday and reads a date back in Indonesian", () => {
    expect(weekday("2026-12-14")).toBe(0);
    expect(weekday("2026-12-13")).toBe(6);
    expect(longDate("2026-12-09")).toBe("9 Desember 2026");
  });
});

describe("typed dates", () => {
  it.each([
    ["0", "0"],
    ["02", "02"],
    ["020", "02/0"],
    ["02/", "02/"],
    ["2/", "02/"],
    ["2/4/", "02/04/"],
    ["2/4/2016", "2016-04-02"],
    ["02042016", "2016-04-02"],
    ["02-04-2016", "2016-04-02"],
    ["2016-04-02", "2016-04-02"],
    ["31022016", "31/02/2016"],
    ["020420167", "2016-04-02"],
    ["", ""],
  ])("reads %j as %j", (text, date) => {
    expect(typedDate(text)).toBe(date);
  });
});

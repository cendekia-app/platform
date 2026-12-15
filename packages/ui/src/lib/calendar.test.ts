import { describe, expect, it } from "vitest";

import { longDate, MONTHS, monthGrid, shift, WEEKDAYS, weekday } from "./calendar";

describe("calendar dates", () => {
  it("names months and weekdays in Indonesian, Monday first", () => {
    expect([MONTHS[0], MONTHS[11]]).toEqual(["Januari", "Desember"]);
    expect([WEEKDAYS[0], WEEKDAYS[6]]).toEqual(["Sen", "Min"]);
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

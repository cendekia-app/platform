import { describe, expect, it } from "vitest";

import { formatMonthYear } from "../index";
import { formatDate, formatDateTime, formatIsoDate, formatTime } from "./date";

// 4 December 2026, 07:05 UTC = 14:05 WIB = 15:05 WITA = 16:05 WIT.
const t = new Date(Date.UTC(2026, 11, 4, 7, 5));

describe("dates", () => {
  it("are written the Indonesian way in the unit's time zone", () => {
    expect(formatDate(t)).toBe("4 Desember 2026");
    expect(formatDate(t, { weekday: true })).toBe("Jumat, 4 Desember 2026");
    expect(formatDate(t, { month: "short" })).toBe("4 Des 2026");
    expect(formatDateTime(t)).toMatch(/^4 Des 2026,? 14\.05$/);
    expect(formatDateTime(t, { timeZone: "Asia/Jayapura" })).toMatch(/16\.05$/);
  });

  it("formats a long month and year in the requested zone without a day", () => {
    // It is already January in WIB, but the stored UTC snapshot is still in December.
    const boundary = new Date("2026-12-31T17:30:00Z");
    expect(formatMonthYear(boundary, { timeZone: "UTC" })).toBe("Desember 2026");
    expect(formatMonthYear(boundary)).toBe("Januari 2027");
  });

  it("write a time of day with its zone's label", () => {
    expect(formatTime(t)).toBe("14.05 WIB");
    expect(formatTime(t, { timeZone: "Asia/Makassar" })).toBe("15.05 WITA");
    expect(formatTime(t, { timeZone: "Asia/Jayapura" })).toBe("16.05 WIT");
  });

  it("give the calendar date in the unit's zone, not in UTC", () => {
    // 13 December 2026, 17:30 UTC is already 14 December at 00.30 WIB.
    const late = new Date(Date.UTC(2026, 11, 13, 17, 30));
    expect(formatIsoDate(late)).toBe("2026-12-14");
    expect(formatIsoDate(t)).toBe("2026-12-04");
  });
});

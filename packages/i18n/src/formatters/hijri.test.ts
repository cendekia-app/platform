import { describe, expect, it } from "vitest";

import { formatHijri, formatHijriMonth, hijriDate } from "./hijri";

const FIRST = "2025-12-21";
const LAST = "2028-01-26";
const next = (iso: string, days = 1) =>
  new Date(Date.parse(`${iso}T00:00:00Z`) + days * 86_400_000).toISOString().slice(0, 10);

const everyDay = () => {
  const days: string[] = [];
  for (let day = FIRST; day <= LAST; day = next(day)) days.push(day);
  return days;
};

describe("hijriDate", () => {
  it.each([
    ["2026-02-19", "1 Ramadan 1447 H"],
    ["2026-06-15", "29 Zulhijah 1447 H"],
    ["2026-06-16", "1 Muharam 1448 H"],
    ["2026-12-25", "16 Rajab 1448 H"],
    ["2027-06-06", "1 Muharam 1449 H"],
  ])("%s is %s", (iso, want) => {
    expect(formatHijri(hijriDate(iso)!)).toBe(want);
  });

  it("counts on by one day, and a month has 29 or 30", () => {
    for (const day of everyDay().slice(1)) {
      const before = hijriDate(next(day, -1))!;
      const newMonth = {
        day: 1,
        month: (before.month % 12) + 1,
        year: before.year + (before.month === 12 ? 1 : 0),
      };
      const follows = [
        ...(before.day < 30 ? [{ ...before, day: before.day + 1 }] : []),
        ...(before.day >= 29 ? [newMonth] : []),
      ];
      expect(follows).toContainEqual(hijriDate(day));
    }
  });

  // An independent calendar: Umm al-Qura is computed for Mecca and stays within a day or two of the ministry's.
  it("starts each month within two days of the Umm al-Qura calendar", () => {
    const other = new Intl.DateTimeFormat("en-u-ca-islamic-umalqura-nu-latn", {
      timeZone: "UTC",
      day: "numeric",
      month: "numeric",
      year: "numeric",
    });
    const key = (iso: string) => {
      const parts = Object.fromEntries(
        other.formatToParts(new Date(`${iso}T00:00:00Z`)).map(({ type, value }) => [type, value]),
      );
      return `${parts["day"]}/${parts["month"]}/${Number.parseInt(parts["year"] ?? "", 10)}`;
    };
    for (const day of everyDay()) {
      const { day: d, month, year } = hijriDate(day)!;
      if (d !== 1) continue;
      const near = [-2, -1, 0, 1, 2].map((shift) => key(next(day, shift)));
      expect(near).toContain(`1/${month}/${year}`);
    }
  });

  it("knows nothing outside the list", () => {
    expect(hijriDate(next(FIRST, -1))).toBeNull();
    expect(hijriDate(next(LAST))).toBeNull();
  });

  it("moves by a day for a school that differs", () => {
    expect(formatHijri(hijriDate("2026-02-18", 1)!)).toBe("1 Ramadan 1447 H");
    expect(formatHijri(hijriDate("2026-02-19", -1)!)).toBe("30 Syakban 1447 H");
  });

  it("names the month alone", () => {
    expect(formatHijriMonth(hijriDate("2026-12-25")!)).toBe("Rajab 1448 H");
  });
});

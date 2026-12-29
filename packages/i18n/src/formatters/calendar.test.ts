import { describe, expect, it } from "vitest";

import {
  formatCalendarDay,
  formatCalendarMonth,
  formatDate,
  formatDateTime,
  formatShortDate,
  speak,
} from "../index";
import { getLocale, locales, overwriteGetLocale } from "../paraglide/runtime.js";

describe.each(locales)("ISO dates with locale %s", (locale) => {
  it("keeps calendar days, month style and zoned instants identical to Date inputs", () => {
    const before = getLocale;
    overwriteGetLocale(() => locale);
    try {
      expect(getLocale()).toBe(locale);
      expect(formatDate("2026-12-04")).toBe("4 Desember 2026");
      expect(formatCalendarDay("2026-12-04")).toBe("4 Desember 2026");
      expect(formatShortDate("2026-12-04")).toBe("4 Des 2026");
      expect(formatCalendarMonth("2026-12")).toBe("Desember 2026");
      for (const timeZone of ["Asia/Jakarta", "Asia/Makassar", "Asia/Jayapura"] as const) {
        for (const iso of ["2026-12-31T15:30:00Z", "2026-12-31T16:30:00Z"]) {
          expect(formatDate(iso, { timeZone })).toBe(formatDate(new Date(iso), { timeZone }));
          expect(formatDateTime(iso, { timeZone })).toBe(
            formatDateTime(new Date(iso), { timeZone }),
          );
        }
      }
    } finally {
      overwriteGetLocale(before);
    }
  });
});

it("uses English when a document speaks English", () => {
  const before = speak("en");
  try {
    expect(formatCalendarDay("2026-12-04")).toBe("4 December 2026");
    expect(formatShortDate("2026-12-04")).toBe("4 Dec 2026");
    expect(formatCalendarMonth("2026-12")).toBe("December 2026");
    expect(formatDateTime("2026-12-31T16:30:00Z", { timeZone: "Asia/Makassar" })).toContain(
      "1 Jan 2027",
    );
  } finally {
    speak(before);
  }
});

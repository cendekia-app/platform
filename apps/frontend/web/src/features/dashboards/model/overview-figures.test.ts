import { describe, expect, it, vi } from "vitest";

import type { FoundationOverview, InstitutionPulse } from "./dashboard-repository";
import {
  foundationTable,
  foundationTotals,
  formatPct,
  monthName,
  pct,
  shortDate,
  waitingCount,
  weekdayName,
  dayOfMonth,
} from "./overview-figures";

const unit = (
  id: string,
  balance: number,
  billingPaid: number,
  closedAt: string | null,
): InstitutionPulse => ({
  id,
  name: id,
  level: id.toUpperCase(),
  students: 100,
  staff: 10,
  balance,
  attendance: 95,
  billingPaid,
  overdue60: 1_000,
  reportCards: { ready: 1, classes: 2 },
  closedAt,
});

describe("percentages", () => {
  it("rounds to one decimal and survives a zero base", () => {
    expect(pct(2, 3)).toBe(66.7);
    expect(pct(1, 0)).toBe(0);
    expect(formatPct(96.4)).toBe("96,4%");
    expect(formatPct(71)).toBe("71%");
  });
});

describe("waitingCount", () => {
  it("sums the rows and is zero for an empty queue", () => {
    expect(waitingCount([{ count: 3 }, { count: 2 }])).toBe(5);
    expect(waitingCount([])).toBe(0);
  });
});

describe("foundationTotals", () => {
  it("adds up the institutions and finds the highest and lowest billing", () => {
    const o = {
      institutions: [unit("tk", 25, 91, "14.10"), unit("sd", 75, 82, null)],
    } as FoundationOverview;
    const t = foundationTotals(o);
    expect([t.balance, t.students, t.staff, t.overdue60, t.closed]).toEqual([
      100, 200, 20, 2_000, 1,
    ]);
    expect(t.highest?.id).toBe("tk");
    expect(t.lowest?.id).toBe("sd");
    expect(t.open.map((i) => i.id)).toEqual(["sd"]);
    expect(t.share(25)).toBe(25);
  });
});

describe("unavailable foundation figures", () => {
  it("excludes unavailable finance figures without treating an eligible zero as missing", () => {
    const present = { ...unit("eligible", 0, 0, null), overdue60: 0 };
    const missing = {
      ...unit("off", 150, 80, "14.10"),
      balance: null,
      billingPaid: null,
      overdue60: null,
    };
    const overview = { institutions: [missing, present] } as FoundationOverview;
    expect(foundationTotals(overview)).toMatchObject({
      balance: 0,
      billingPaid: 0,
      overdue60: 0,
      students: 200,
      closed: 0,
    });
    expect(foundationTable(overview, []).rows).toEqual([
      ["off", "100", "", "", "1/2", ""],
      ["eligible", "100", "Rp 0", "0%", "1/2", "Rp 0"],
    ]);
  });
});

describe("dates", () => {
  it("formats every day of a leap year equivalently without building a formatter per day", () => {
    const days = Array.from({ length: 366 }, (_, i) =>
      new Date(Date.UTC(2028, 0, i + 1)).toISOString().slice(0, 10),
    );
    const baseline = new Intl.DateTimeFormat("id-ID", {
      day: "numeric",
      month: "short",
      timeZone: "UTC",
    });
    const expected = days.map((day) => baseline.format(new Date(day)));
    const constructor = vi.spyOn(Intl, "DateTimeFormat");
    try {
      expect(days.map(shortDate)).toEqual(expected);
      expect(constructor).not.toHaveBeenCalled();
    } finally {
      constructor.mockRestore();
    }
  });

  it("names the month and a short day in Indonesian", () => {
    expect(monthName("2026-11")).toBe("November");
    expect(shortDate("2026-12-19")).toBe("19 Des");
    expect(weekdayName("2026-12-17")).toBe("Kamis");
    expect(dayOfMonth("2026-12-07")).toBe(7);
  });
});

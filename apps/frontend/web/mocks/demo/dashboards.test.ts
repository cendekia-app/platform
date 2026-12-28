import { describe, expect, it, vi } from "vitest";

import * as periodRange from "~/features/dashboards/model/period-range";

import { foundationOverviewOf, schoolOverviewOf } from "./dashboards";
import { scenario } from "./scenario";
import { seedTenant } from "./seed";

const data = seedTenant(scenario.tenants[0]!, scenario.schoolYear);
const now = new Date(2026, 11, 14, 9, 0);
const unit = data.units[1]!;
const period = { key: "30d", compare: true } as const;

describe("demo school overview", () => {
  it("counts pupils, rombel and staff from the seeded records", () => {
    const o = schoolOverviewOf(data, unit.id, now, period);
    expect(o.attendance?.today.total).toBe(
      data.students.filter((s) => s.unitId === unit.id).length,
    );
    expect(o.reportCards.classes).toBe(data.classGroups.filter((c) => c.unitId === unit.id).length);
    expect(o.attendance?.byClass.flatMap((g) => g.rombels)).toHaveLength(o.reportCards.classes);
    expect(o.month).toBe("2026-12");
    expect(o.attendance?.daily).toHaveLength(30);
  });

  it("draws the same figures on every load", () => {
    expect(schoolOverviewOf(data, unit.id, now, period)).toEqual(
      schoolOverviewOf(data, unit.id, now, period),
    );
  });

  it("uses the same observations when changing window or comparing their dates", () => {
    const d = new Date("2026-12-14T17:30:00Z");
    const today = schoolOverviewOf(data, unit.id, d, { key: "today", compare: true }).attendance;
    const dates = schoolOverviewOf(data, unit.id, d, {
      key: "custom",
      from: "2026-12-14",
      to: "2026-12-15",
      compare: false,
    }).attendance;
    expect(today?.daily).toEqual([
      { label: "15 Des", value: dates?.daily?.[1]?.value, prior: dates?.daily?.[0]?.value },
    ]);
    expect(dates?.daily?.map((point) => point.prior)).toEqual([null, null]);
    expect(dates?.trendChange).toBeNull();
  });

  it("keeps every date in an allowed leap-year custom range", () => {
    const o = schoolOverviewOf(data, unit.id, new Date("2026-12-14T17:30:00Z"), {
      key: "custom",
      from: "2024-01-01",
      to: "2024-12-31",
      compare: false,
    });
    expect(o.attendance?.daily).toHaveLength(366);
    expect(o.attendance?.daily?.[0]?.label).toBe("1 Jan");
    expect(o.attendance?.daily?.at(-1)?.label).toBe("31 Des");
  });

  it.each([[[]], [["summary"]]])(
    "skips range work entirely for a school without attendance (enabled parts: %j)",
    (parts) => {
      const historic = {
        key: "custom",
        from: "2024-01-01",
        to: "2024-12-31",
        compare: false,
      } as const;
      const time = new Date("2026-12-14T17:30:00Z");
      const withAttendance = {
        ...data,
        units: data.units.map((u) =>
          u.id === unit.id ? { ...u, modules: { ...u.modules, attendance: parts } } : u,
        ),
      };
      const withoutAttendance = {
        ...withAttendance,
        units: withAttendance.units.map((u) =>
          u.id === unit.id
            ? {
                ...u,
                modules: Object.fromEntries(
                  Object.entries(u.modules).filter(([k]) => k !== "attendance"),
                ),
              }
            : u,
        ),
      };
      const resolve = vi.spyOn(periodRange, "resolvePeriodRange");
      try {
        const available = schoolOverviewOf(withAttendance, unit.id, time, historic);
        expect(resolve).toHaveBeenCalledOnce();
        expect(available.attendance?.daily).toHaveLength(366);
        expect(available.attendance?.daily?.at(-1)?.label).toBe("31 Des");
        resolve.mockClear();

        const unavailable = schoolOverviewOf(withoutAttendance, unit.id, time, historic);
        expect(resolve).not.toHaveBeenCalled();
        expect(unavailable).toEqual({ ...available, attendance: null });
      } finally {
        resolve.mockRestore();
      }
    },
  );

  it("does not truncate a short civil range across year 99", () => {
    const range = { key: "custom", from: "0099-12-30", to: "0100-01-01", compare: true } as const;
    const overview = schoolOverviewOf(data, unit.id, now, range);
    expect(overview.attendance?.daily?.map((point) => point.label)).toEqual([
      "30 Des 0099",
      "31 Des 0099",
      "1 Jan 0100",
    ]);
  });

  it("keeps the real school snapshot and omits a rejected custom trend instead of returning fallback points", () => {
    const time = new Date("2025-01-02T04:00:00Z");
    const valid = { key: "custom", from: "2024-01-01", to: "2024-12-31", compare: true } as const;
    const selected = schoolOverviewOf(data, unit.id, time, valid);
    expect(selected.attendance?.daily).toHaveLength(366);
    expect(selected.attendance?.daily?.[0]?.prior).toBeTypeOf("number");
    const unavailable = schoolOverviewOf(data, unit.id, time, { ...valid, to: "2025-01-01" });
    expect(unavailable).toEqual({
      ...selected,
      attendance: { ...selected.attendance, period: null, trendChange: null, daily: null },
    });
    expect(unavailable.attendance?.today.total).toBeGreaterThan(0);
  });

  it("uses supplied semester dates and does not infer a term during the holiday gap", () => {
    // The parity prototype's synthetic terms leave a gap after 19 December and start term 2 on 5 January.
    const calendar = {
      year: { name: "2026/2027", from: "2026-07-01", to: "2027-06-30" },
      semesters: [
        { number: 1, from: "2026-07-13", to: "2026-12-19" },
        { number: 2, from: "2027-01-05", to: "2027-06-26" },
      ],
    } as const;
    const semester = { key: "semester", compare: true } as const;
    const gap = new Date("2026-12-22T02:00:00Z");
    const { attendance } = schoolOverviewOf(data, unit.id, gap, semester, calendar);
    expect(attendance?.period).toBeNull();
    expect(attendance?.daily).toHaveLength(20);
    expect(attendance?.trendChange).toBeNull();

    const year = schoolOverviewOf(data, unit.id, gap, { key: "year", compare: false }, calendar);
    expect(year.attendance?.daily?.[0]?.label).toBe("1 Jul");
    expect(year.attendance?.daily?.at(-1)?.label).toBe("22 Des");

    const inTerm = new Date("2027-01-06T02:00:00Z");
    const o = schoolOverviewOf(data, unit.id, inTerm, semester, calendar);
    expect(o.attendance?.daily?.map((d) => d.label)).toEqual(["5 Jan", "6 Jan"]);
  });

  it("keeps the money in whole rupiah", () => {
    const { billing, bos, savings } = schoolOverviewOf(data, unit.id, now, period);
    for (const v of [billing.billed, billing.paid, billing.overdue60, bos.spent, savings.balance])
      expect(Number.isSafeInteger(v)).toBe(true);
  });
});

describe("demo foundation overview", () => {
  it("takes the reporting term from the synthetic grading snapshot, not the clock", () => {
    const time = new Date("2027-01-10T18:00:00Z");
    const o = foundationOverviewOf(data, time);
    expect(o.reportCardTerm).toEqual({ schoolYear: "2026/2027", semester: 1 });
    const other = foundationOverviewOf(data, time, {
      term: { schoolYear: "2026/2027", semester: 2 },
    });
    expect(other.reportCardTerm).toEqual({ schoolYear: "2026/2027", semester: 2 });
  });

  it("keeps zero report-card counts as available, but does not label an absent report", () => {
    const empty = foundationOverviewOf({ ...data, classGroups: [] }, now);
    expect(empty.reportCardTerm).not.toBeNull();
    expect(empty.institutions.some((i) => i.reportCards?.ready === 0)).toBe(true);

    const withoutGrading = {
      ...data,
      units: data.units.map((u) => ({
        ...u,
        modules: Object.fromEntries(Object.entries(u.modules).filter(([key]) => key !== "grading")),
      })),
    };
    const absent = foundationOverviewOf(withoutGrading, now);
    expect(absent.reportCardTerm).toBeNull();
    expect(absent.institutions.every((i) => i.reportCards === null)).toBe(true);
  });

  it("lists every unit and ends the monthly balances on today's balance", () => {
    const o = foundationOverviewOf(data, now);
    expect(o.institutions.map((i) => i.id)).toEqual(data.units.map((u) => u.id));
    const last = o.monthly.at(-1)!;
    for (const i of o.institutions) expect(last[i.id]).toBe(i.balance);
    expect(last.label).toBe("Des");
  });
});

import { describe, expect, it } from "vitest";

import { foundationOverviewOf, schoolOverviewOf } from "./dashboards";
import { scenario } from "./scenario";
import { seedTenant } from "./seed";

const data = seedTenant(scenario.tenants[0]!, scenario.schoolYear);
const now = new Date(2026, 11, 14, 9, 0);
const unit = data.units[1]!;

describe("demo school overview", () => {
  it("counts pupils, rombel and staff from the seeded records", () => {
    const o = schoolOverviewOf(data, unit.id, now);
    expect(o.attendance.today.total).toBe(data.students.filter((s) => s.unitId === unit.id).length);
    expect(o.reportCards.classes).toBe(data.classGroups.filter((c) => c.unitId === unit.id).length);
    expect(o.attendance.byClass.flatMap((g) => g.rombels)).toHaveLength(o.reportCards.classes);
    expect(o.month).toBe("2026-12");
    expect(o.attendance.daily).toHaveLength(20);
  });

  it("draws the same figures on every load", () => {
    expect(schoolOverviewOf(data, unit.id, now)).toEqual(schoolOverviewOf(data, unit.id, now));
  });

  it("keeps the money in whole rupiah", () => {
    const { billing, bos, savings } = schoolOverviewOf(data, unit.id, now);
    for (const v of [billing.billed, billing.paid, billing.overdue60, bos.spent, savings.balance])
      expect(Number.isSafeInteger(v)).toBe(true);
  });
});

describe("demo foundation overview", () => {
  it("lists every unit and ends the monthly balances on today's balance", () => {
    const o = foundationOverviewOf(data, now);
    expect(o.institutions.map((i) => i.id)).toEqual(data.units.map((u) => u.id));
    const last = o.monthly.at(-1)!;
    for (const i of o.institutions) expect(last[i.id]).toBe(i.balance);
    expect(last.label).toBe("Des");
  });
});

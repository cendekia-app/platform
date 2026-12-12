import { describe, expect, it } from "vitest";

import { balanceOf } from "./savings";
import { scenario, type TenantScenario } from "./scenario";
import { type DemoData, seedTenant } from "./seed";

const seedAll = () => scenario.tenants.map((t) => seedTenant(t, scenario.schoolYear));
const classGroupsOf = (t: TenantScenario) =>
  t.units.flatMap((u) => u.gradeLevels.flatMap((g) => g.classGroups));

describe("seedTenant", () => {
  it("builds the same records from the same scenario", () => {
    expect(seedAll()).toEqual(seedAll());
  });

  it("gives each tenant its own records", () => {
    const ids = seedAll().flatMap((d) => d.students.map((s) => s.id));
    expect(new Set(ids).size).toBe(ids.length);
  });

  it("leaves every record of the other units unchanged when a unit is added or changed", () => {
    const tenant = scenario.tenants[0]!;
    const [first, ...rest] = tenant.units;
    const added = { ...first!, key: "mi", name: "MI Bina Bangsa", level: "mi" as const };
    const changed = {
      ...tenant,
      units: [added, { ...first!, staff: first!.staff + 5 }, ...rest],
    };
    const before = seedTenant(tenant, scenario.schoolYear);
    const after = seedTenant(changed, scenario.schoolYear);
    const others = new Set(before.units.slice(1).map((u) => u.id));
    const ofOthers = (d: DemoData) => d.students.filter((s) => others.has(s.unitId));
    expect(ofOthers(after)).toEqual(ofOthers(before));
    expect(after.units.slice(2)).toEqual(before.units.slice(1));
  });

  describe.each(scenario.tenants)("$id", (tenant) => {
    const data = seedTenant(tenant, scenario.schoolYear);

    it("matches the scenario's units, class groups, rolls and staff", () => {
      expect(data.units.map((u) => u.name)).toEqual(tenant.units.map((u) => u.name));
      expect(data.classGroups.map((c) => c.name)).toEqual(classGroupsOf(tenant));
      for (const [i, unit] of data.units.entries()) {
        const students = data.students.filter((s) => s.unitId === unit.id);
        expect(students).toHaveLength(tenant.units[i]!.students);
        expect(data.staff.filter((s) => s.unitId === unit.id)).toHaveLength(tenant.units[i]!.staff);
      }
    });

    it("enrols every student in exactly one class group of their own unit", () => {
      const classGroups = new Map(data.classGroups.map((c) => [c.id, c]));
      expect(data.enrolments).toHaveLength(data.students.length);
      for (const student of data.students) {
        const enrolments = data.enrolments.filter((e) => e.studentId === student.id);
        expect(enrolments).toHaveLength(1);
        expect(classGroups.get(enrolments[0]!.classGroupId)?.unitId).toBe(student.unitId);
      }
    });

    it("keeps rolls of one unit within one pupil of each other", () => {
      for (const unit of data.units) {
        const sizes = data.classGroups
          .filter((c) => c.unitId === unit.id)
          .map((c) => data.enrolments.filter((e) => e.classGroupId === c.id).length);
        expect(Math.max(...sizes) - Math.min(...sizes)).toBeLessThanOrEqual(1);
      }
    });

    it("gives every student a unique NIS in their unit, a guardian and no national ids", () => {
      const guardians = new Set(data.guardians.map((g) => g.id));
      for (const unit of data.units) {
        const nis = data.students.filter((s) => s.unitId === unit.id).map((s) => s.nis);
        expect(new Set(nis).size).toBe(nis.length);
      }
      for (const student of data.students) {
        expect(student.nis).toMatch(/^\d{7}$/);
        expect(guardians.has(student.guardianId)).toBe(true);
        expect(student).not.toHaveProperty("nisn");
        expect(student).not.toHaveProperty("nik");
      }
    });

    it("gives every class group its own homeroom teacher from its unit", () => {
      const staff = new Map(data.staff.map((s) => [s.id, s]));
      const homerooms = data.classGroups.map((c) => c.homeroomStaffId);
      expect(new Set(homerooms).size).toBe(homerooms.length);
      for (const group of data.classGroups) {
        const teacher = staff.get(group.homeroomStaffId);
        expect(teacher).toMatchObject({ unitId: group.unitId, position: "teacher" });
      }
    });

    it("opens a savings account per student only where Tabungan is on, with balances that sum their lines", () => {
      const hasSavings = new Set(
        data.units.filter((u) => u.modules.finance?.includes("savings")).map((u) => u.id),
      );
      const students = data.students.filter((s) => hasSavings.has(s.unitId)).map((s) => s.id);
      expect(data.savingsAccounts.map((a) => a.studentId)).toEqual(students);
      const accounts = new Set(data.savingsAccounts.map((a) => a.id));
      for (const entry of data.ledger) {
        expect(accounts.has(entry.accountId)).toBe(true);
        expect(Number.isInteger(entry.amount) && entry.amount > 0).toBe(true);
      }
      for (const account of data.savingsAccounts)
        expect(balanceOf(data, account.id)).toBe(
          data.ledger
            .filter((e) => e.accountId === account.id)
            .reduce((sum, e) => sum + e.amount, 0),
        );
    });

    it("uses uuid-shaped ids, as the API expects", () => {
      const ids = [...data.units, ...data.classGroups, ...data.students].map((x) => x.id);
      for (const id of ids)
        expect(id).toMatch(/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/);
    });
  });
});

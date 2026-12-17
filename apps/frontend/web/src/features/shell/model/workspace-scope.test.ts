import { describe, expect, it } from "vitest";

import type { Workspace } from "./shell-repository";
import { currentUnitLabel, foundationShort, scopeOf, unitOf } from "./workspace-scope";

const tk = { id: "unit-tk", name: "TK Contoh" };
const sd = { id: "unit-sd", name: "SD Contoh" };
const foundationAdmin: Workspace = {
  foundation: "Yayasan Contoh",
  units: [tk, sd],
  acrossUnits: true,
  person: null,
  trial: null,
};
const treasurer: Workspace = { ...foundationAdmin, units: [sd], acrossUnits: false };
const standalone: Workspace = { ...foundationAdmin, foundation: null };

describe("scopeOf", () => {
  it.each([
    ["a unit the person may open", foundationAdmin, "unit-sd", { kind: "unit", unit: sd }],
    ["no unit, across units", foundationAdmin, null, { kind: "foundation" }],
    ["another tenant's unit, across units", foundationAdmin, "unit-x", { kind: "foundation" }],
    ["no unit, one unit's role", treasurer, null, { kind: "unit", unit: sd }],
    ["a unit outside the role", treasurer, "unit-tk", { kind: "unit", unit: sd }],
    ["no foundation to oversee", standalone, null, { kind: "unit", unit: tk }],
    ["no unit at all", { ...treasurer, units: [] }, null, null],
  ] as const)("%s", (_, workspace, unit, scope) => {
    expect(scopeOf(workspace, unit)).toEqual(scope);
  });
});

describe("unitOf", () => {
  it("sends no unit for the foundation overview and the unit's id otherwise", () => {
    expect(unitOf({ kind: "foundation" })).toBeNull();
    expect(unitOf({ kind: "unit", unit: sd })).toBe("unit-sd");
  });
});

describe("foundationShort", () => {
  it.each([
    ["Yayasan Pendidikan Bina Bangsa", "Bina Bangsa"],
    ["Yayasan Al Hikmah", "Al Hikmah"],
    ["yayasan  pendidikan  Nusantara", "Nusantara"],
    ["Perkumpulan Sekolah Kita", "Perkumpulan Sekolah Kita"],
    ["Yayasan", "Yayasan"],
    ["Yayasan Pendidikan", "Yayasan Pendidikan"],
    ["Yayasan Pendidikanku", "Pendidikanku"],
  ])("%s reads %s", (name, short) => {
    expect(foundationShort(name)).toBe(short);
  });
});

describe("currentUnitLabel", () => {
  it.each([
    [{ name: "Unit Contoh" }, "Unit Contoh"],
    [{ name: "Unit Contoh", level: "   " }, "Unit Contoh"],
    [{ name: "Unit Contoh", level: " MTs " }, "MTs Unit Contoh"],
    [{ name: "MTs", level: "MTS" }, "MTs"],
    [{ name: "MTs–Contoh", level: "MTS" }, "MTs–Contoh"],
    [{ name: "TK Contoh", level: "tk" }, "TK Contoh"],
    [{ name: "MItra Contoh", level: "MI" }, "MI MItra Contoh"],
  ])("formats %o as %s", (unit, label) => {
    expect(currentUnitLabel(unit)).toBe(label);
  });
});

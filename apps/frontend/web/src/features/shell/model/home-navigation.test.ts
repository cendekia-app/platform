import { describe, expect, it } from "vitest";

import { homeGroups, homePageLabel, isFamilyOnly } from "./home-navigation";
import type { RoleKey } from "./lenses";

/** Every module the topics read from, bought. */
const everything = [
  "grading",
  "academic",
  "attendance",
  "finance",
  "accounting",
  "affairs",
  "hr",
  "payroll",
  "learning",
  "administration",
  "library",
  "canteen",
].map((module) => ({ module, state: "active" as const }));

const shape = (roles: RoleKey[], entitlements = everything, tier = false) =>
  homeGroups(roles, entitlements, tier).map((g) => ({
    label: g.label?.() ?? null,
    items: g.items.map((i) => `${i.label()} ${i.route}`),
  }));

describe("homeGroups", () => {
  it("gives a superadmin at the foundation tier the prototype's Beranda: Dasbor and Kerja", () => {
    expect(shape(["superadmin"], everything, true)).toEqual([
      {
        label: "Dasbor",
        items: [
          "Ringkasan /",
          "Akademik /dashboards/academic",
          "Kehadiran /dashboards/attendance",
          "Keuangan /dashboards/finance",
          "Kesiswaan /dashboards/students",
          "Kepegawaian /dashboards/staff",
          "Tabungan /dashboards/savings",
          "Pembelajaran /dashboards/learning",
          "Sarpras /dashboards/facilities",
        ],
      },
      {
        label: "Kerja",
        items: ["Tugas /tasks", "Persetujuan /approvals", "Kalender /calendar"],
      },
    ]);
  });

  it("adds a unit's own topics for a superadmin inside one unit", () => {
    const [dashboards] = shape(["superadmin"]);
    expect(dashboards?.items.slice(-4)).toEqual([
      "Bimbingan /dashboards/counseling",
      "Perpustakaan /dashboards/library",
      "Kantin /dashboards/canteen",
      "Persuratan /dashboards/services",
    ]);
  });

  it("drops a topic whose modules the scope has not bought", () => {
    const savingsOnly = [{ module: "finance", state: "active" as const, parts: ["savings"] }];
    expect(shape(["teller"], savingsOnly)).toEqual([
      { label: "Dasbor", items: ["Ringkasan /", "Tabungan /dashboards/savings"] },
      { label: "Kerja", items: ["Tugas /tasks"] },
    ]);
  });

  it.each([
    ["a role with no topics bought", ["teller"] as RoleKey[], [], ["Dasbor /", "Tugas /tasks"]],
    ["a guardian", ["guardian"] as RoleKey[], everything, ["Beranda /"]],
  ])("lists one untitled section for %s", (_, roles, entitlements, items) => {
    expect(shape(roles, entitlements)).toEqual([{ label: null, items }]);
  });

  it("shows the existing calendar route exactly once for operators, even with another role", () => {
    for (const roles of [["operator"], ["operator", "homeroom_teacher"]] satisfies RoleKey[][]) {
      const routes = homeGroups(roles, everything, false).flatMap((group) =>
        group.items.map((item) => item.route),
      );
      expect(routes.filter((route) => route === "/calendar")).toEqual(["/calendar"]);
      expect(routes.filter((route) => route === "/tasks")).toEqual(["/tasks"]);
    }
  });

  it("joins the topics and shared pages of every role a person holds, once each", () => {
    const [dashboards, work] = shape(["teller", "homeroom_teacher"]);
    expect(dashboards?.items).toEqual([
      "Ringkasan /",
      "Tabungan /dashboards/savings",
      "Kantin /dashboards/canteen",
      "Akademik /dashboards/academic",
      "Kehadiran /dashboards/attendance",
    ]);
    expect(work?.items).toEqual(["Tugas /tasks", "Kalender /calendar"]);
  });
});

describe("homePageLabel", () => {
  it.each([
    ["/dashboards/library", "Perpustakaan"],
    ["/approvals", "Persetujuan"],
    ["/", undefined],
    ["/dashboards/unknown", undefined],
  ])("names %s", (route, label) => {
    expect(homePageLabel(route)?.()).toBe(label);
  });
});

describe("isFamilyOnly", () => {
  it.each([
    [["guardian"], true],
    [["guardian", "homeroom_teacher"], false],
    [["treasurer"], false],
    [[], false],
  ] as const)("reads %j as %s", (roles, want) => {
    expect(isFamilyOnly(roles)).toBe(want);
  });
});

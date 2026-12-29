import { describe, expect, it } from "vitest";

import { homeGroups, homePageLabel, isFamilyOnly } from "./home-navigation";
import type { RoleKey } from "./lenses";

const shape = (roles: RoleKey[]) =>
  homeGroups(roles).flatMap((g) => g.items.map((i) => `${i.label()} ${i.route}`));

describe("homeGroups", () => {
  it.each<[RoleKey[], string[]]>([
    [["teller"], ["Dasbor /", "Tugas /tasks"]],
    [["principal"], ["Dasbor /", "Tugas /tasks", "Persetujuan /approvals", "Kalender /calendar"]],
    [["guardian"], ["Beranda /"]],
    [
      ["teller", "homeroom_teacher"],
      ["Dasbor /", "Tugas /tasks", "Kalender /calendar"],
    ],
    [
      ["operator", "homeroom_teacher"],
      ["Dasbor /", "Tugas /tasks", "Kalender /calendar"],
    ],
  ])("lists the shared pages of %j once each, after the dashboard", (roles, items) => {
    expect(shape(roles)).toEqual(items);
  });
});

describe("homePageLabel", () => {
  it.each([
    ["/approvals", "Persetujuan"],
    ["/", undefined],
    ["/dashboards/library", undefined],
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

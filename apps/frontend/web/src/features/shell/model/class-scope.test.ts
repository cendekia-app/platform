import { describe, expect, it } from "vitest";

import { ALL_CLASSES, classScope, type ScopeClassGroup } from "./class-scope";

const grades = [
  { id: "g8", name: "Kelas 8", position: 2 },
  { id: "g7", name: "Kelas 7", position: 1 },
];
const c7a: ScopeClassGroup = { id: "c-7a", name: "7A", gradeLevelId: "g7" };
const c7b: ScopeClassGroup = { id: "c-7b", name: "7B", gradeLevelId: "g7" };
const c8a: ScopeClassGroup = { id: "c-8a", name: "8A", gradeLevelId: "g8" };
const kids = [
  { id: "s1", name: "Aisyah" },
  { id: "s2", name: "Bilal" },
];
const base = { gradeLevels: grades, children: [], requested: null };

describe("classScope", () => {
  it("shows only a label for a homeroom teacher with one class", () => {
    const scope = classScope({ ...base, lens: "kelas", classGroups: [c7a] });
    expect(scope).toMatchObject({
      showSelector: false,
      selected: "c-7a",
      label: "Kelas 7A",
      className: "7A",
    });
    expect(scope.options).toHaveLength(1);
  });

  it("offers two classes, opens on the first and has no combined view", () => {
    const scope = classScope({ ...base, lens: "kelas", classGroups: [c8a, c7a] });
    expect(scope.showSelector).toBe(true);
    expect(scope.options.map((o) => o.value)).toEqual(["c-7a", "c-8a"]);
    expect(scope.selected).toBe("c-7a");
  });

  it("keeps a requested class the caller leads", () => {
    const scope = classScope({
      ...base,
      lens: "kelas",
      classGroups: [c7a, c8a],
      requested: "c-8a",
    });
    expect(scope).toMatchObject({ selected: "c-8a", label: "Kelas 8A" });
  });

  it("lets a treasurer pick all classes or one, ordered by grade level", () => {
    const scope = classScope({ ...base, lens: "kelola", classGroups: [c8a, c7b, c7a] });
    expect(scope.options.map((o) => o.value)).toEqual([ALL_CLASSES, "c-7a", "c-7b", "c-8a"]);
    expect(scope.options[1]?.group).toBe("Kelas 7");
    expect(scope).toMatchObject({
      showSelector: true,
      selected: ALL_CLASSES,
      label: "Semua kelas",
      className: null,
    });
  });

  it("treats Pantau like Kelola", () => {
    const scope = classScope({ ...base, lens: "pantau", classGroups: [c7a], requested: "c-7a" });
    expect(scope.selected).toBe("c-7a");
    expect(scope.showSelector).toBe(true);
  });

  it("has nothing to choose when the unit has no class group", () => {
    expect(classScope({ ...base, lens: "kelola", classGroups: [] }).showSelector).toBe(false);
    expect(classScope({ ...base, lens: "kelas", classGroups: [] }).kind).toBe("none");
  });

  it("shows a guardian's only child as a label", () => {
    const scope = classScope({ ...base, lens: "pribadi", classGroups: [], children: [kids[0]!] });
    expect(scope).toMatchObject({ kind: "child", showSelector: false, label: "Aisyah" });
  });

  it("offers a guardian's two children and honours the request", () => {
    const scope = classScope({
      ...base,
      lens: "pribadi",
      classGroups: [],
      children: kids,
      requested: "s2",
    });
    expect(scope).toMatchObject({ showSelector: true, selected: "s2", label: "Bilal" });
  });

  it.each([
    ["kelas", "c-9z"],
    ["kelola", "c-9z"],
    ["pribadi", "s9"],
  ] as const)("falls back to the default for an unknown id on %s", (lens, requested) => {
    const scope = classScope({ ...base, lens, classGroups: [c7a, c8a], children: kids, requested });
    expect(scope.selected).toBe(lens === "kelola" ? ALL_CLASSES : lens === "kelas" ? "c-7a" : "s1");
  });

  it("is empty without a lens", () => {
    expect(classScope({ ...base, lens: undefined, classGroups: [c7a] }).kind).toBe("none");
  });
});

describe("classScope chosen", () => {
  it("is true only when the URL names an option", () => {
    const input = { ...base, lens: "kelas" as const, classGroups: [c7a, c8a] };
    expect(classScope({ ...input, requested: "c-8a" }).chosen).toBe(true);
    expect(classScope({ ...input, requested: null }).chosen).toBe(false);
    expect(classScope({ ...input, requested: "c-9z" }).chosen).toBe(false);
  });
});

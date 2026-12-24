import type {
  ClassGroup,
  GradeLevel,
  RolloverClass,
  SchoolYear,
  YearRolloverSummary,
} from "@cendekia/api-client/roster";
import { describe, expect, test } from "vitest";

import {
  classResult,
  classTarget,
  currentView,
  likelyTarget,
  nextName,
  outcomesOf,
  targetsFor,
} from "./plan";

const year = (id: string, status: SchoolYear["status"], endsOn: string) =>
  ({ id, status, endsOn }) as SchoolYear;
const plan = (id: string, sourceYearId: string, targetYearId: string) =>
  ({ id, sourceYearId, targetYearId, status: "locked" }) as YearRolloverSummary;

describe("what the page is about", () => {
  const years = [year("a", "closed", "2027-06-30"), year("b", "active", "2028-06-30")];
  test("a year that just opened shows its result until the next one comes near", () => {
    const plans = [plan("p1", "a", "b")];
    expect(currentView(years, plans, "2027-07-01")).toEqual({ kind: "plan", id: "p1" });
    expect(currentView(years, plans, "2028-02-01")).toEqual({ kind: "start", year: years[1] });
  });
  test("a plan for the running year comes first", () => {
    const plans = [plan("p2", "b", "c"), plan("p1", "a", "b")];
    expect(currentView(years, plans, "2027-07-01")).toEqual({ kind: "plan", id: "p2" });
  });
  test("a school without a plan starts one, and without a running year cannot", () => {
    expect(currentView(years, [], "2027-08-01").kind).toBe("start");
    expect(currentView(years.slice(0, 1), [], "2027-08-01").kind).toBe("none");
  });
});

const grades = [
  { id: "g6", position: 6 },
  { id: "g4", position: 4 },
  { id: "g5", position: 5 },
].map((grade) => ({ ...grade, archived: false })) as GradeLevel[];
const groups = [
  { id: "5b", name: "5B", gradeLevelId: "g5" },
  { id: "5a", name: "5A", gradeLevelId: "g5" },
  { id: "4a", name: "4A", gradeLevelId: "g4" },
  { id: "old", name: "5C", gradeLevelId: "g5", archived: true },
] as ClassGroup[];
const four = {
  classGroupId: "s4",
  gradeLevelId: "g4",
  name: "4A",
  mayGraduate: false,
  pupils: 28,
  promoted: 27,
  repeated: 1,
  graduated: 0,
  undecided: 0,
  targets: [
    { classGroupId: "5b", name: "5B", count: 2 },
    { classGroupId: "5a", name: "5A", count: 25 },
  ],
} satisfies RolloverClass;
const six = { ...four, gradeLevelId: "g6", mayGraduate: true, targets: [] };
const loose = { ...four, name: "", classGroupId: undefined, gradeLevelId: undefined, targets: [] };

test("only the classes that fit a decision are offered", () => {
  const ids = (outcome: "promote" | "repeat" | "graduate", row: RolloverClass) =>
    targetsFor(outcome, row, groups, grades).map(({ id }) => id);
  expect(ids("promote", four)).toEqual(["5a", "5b"]);
  expect(ids("repeat", four)).toEqual(["4a"]);
  expect(ids("graduate", six)).toEqual([]);
  expect(ids("promote", loose)).toEqual(["4a", "5a", "5b"]);
});

test("a class goes where most of it already goes", () => {
  expect(likelyTarget(four, targetsFor("promote", four, groups, grades))).toBe("5a");
  expect(likelyTarget(four, targetsFor("repeat", four, groups, grades))).toBe("4a");
  const both = [{ id: "4b", name: "4B" }, ...groups.slice(2, 3)] as ClassGroup[];
  expect(likelyTarget(four, both)).toBe("4a");
  expect(likelyTarget(loose, groups)).toBeUndefined();
});

test("the last grade graduates, and a pupil without a class is only placed", () => {
  expect(outcomesOf(four, grades)).toEqual(["promote", "repeat"]);
  expect(outcomesOf(six, grades)).toEqual(["graduate", "repeat"]);
  expect(outcomesOf(loose, grades)).toEqual(["promote"]);
});

test("a class says what happens to it in a few words", () => {
  expect(classResult(four)).toBe("27 naik, 1 tinggal");
  expect(classTarget(four)).toBe("5B, 5A");
  expect(classTarget({ ...six, graduated: 28 })).toBe("Lulus");
  expect(nextName("2026/2027")).toBe("2027/2028");
});

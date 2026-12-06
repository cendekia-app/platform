import { describe, expect, it } from "vitest";

import {
  formatSchoolYear,
  parseSchoolYear,
  schoolYearDates,
  schoolYearOf,
  semesterOf,
} from "./school-year";

describe("school year", () => {
  it("starts in July", () => {
    expect(schoolYearOf(new Date(2026, 6, 1))).toEqual({ start: 2026, end: 2027 });
    expect(schoolYearOf(new Date(2027, 5, 30))).toEqual({ start: 2026, end: 2027 });
    expect(semesterOf(new Date(2026, 11, 4))).toBe(1);
    expect(semesterOf(new Date(2027, 0, 5))).toBe(2);
  });
  it("writes and reads 2026/2027", () => {
    expect(formatSchoolYear({ start: 2026, end: 2027 })).toBe("2026/2027");
    expect(parseSchoolYear(" 2026/2027 ")).toEqual({ start: 2026, end: 2027 });
    for (const bad of ["2026/2028", "2026-2027", "26/27", ""])
      expect(parseSchoolYear(bad)).toBeNull();
  });
  it("gives each semester's first and last day", () => {
    const y = { start: 2026, end: 2027 };
    expect(schoolYearDates(y, 1)).toEqual({
      from: new Date(2026, 6, 1),
      to: new Date(2026, 11, 31),
    });
    expect(schoolYearDates(y, 2)).toEqual({
      from: new Date(2027, 0, 1),
      to: new Date(2027, 5, 30),
    });
    expect(schoolYearDates(y)).toEqual({ from: new Date(2026, 6, 1), to: new Date(2027, 5, 30) });
  });
});

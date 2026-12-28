import type { Graduation } from "@cendekia/api-client/administration";
import type { ClassGroup, GradeLevel, SchoolYear } from "@cendekia/api-client/roster";
import { describe, expect, it } from "vitest";

import { lastGradeFirst, missingLines, usualDay, yearOn } from "./graduation";

const group = (name: string, gradeLevelId: string, archived = false) =>
  ({ id: name, name, gradeLevelId, archived }) as ClassGroup;
const grades = [
  { id: "g5", position: 5, archived: false },
  { id: "g6", position: 6, archived: false },
  { id: "g7", position: 7, archived: true },
] as GradeLevel[];
const year = { startsOn: "2026-07-13", endsOn: "2027-06-18" } as SchoolYear;

describe("graduation", () => {
  it("offers the last grade first and leaves archived classes out", () => {
    expect(
      lastGradeFirst(
        [group("5A", "g5"), group("6B", "g6"), group("6A", "g6"), group("6C", "g6", true)],
        grades,
      ),
    ).toEqual([
      { id: "6A", name: "6A", last: true },
      { id: "6B", name: "6B", last: true },
      { id: "5A", name: "5A", last: false },
    ]);
  });

  it("starts at the first Monday of June", () => {
    expect(usualDay(year)).toBe("2027-06-07");
    expect(usualDay({ ...year, endsOn: "2026-06-19" })).toBe("2026-06-01");
    expect(usualDay({ ...year, endsOn: "2025-06-20" })).toBe("2025-06-02");
  });

  it("finds the school year of a day", () => {
    expect(yearOn([year], "2027-06-18")).toBe(year);
    expect(yearOn([year], "2027-07-01")).toBeUndefined();
  });

  it("says what is missing without listing a whole class", () => {
    const pupils = Array.from({ length: 9 }, (_, index) => ({
      pupil: { name: `Murid ${index}` },
      missing: ["decision"],
    }));
    const lines = missingLines({ subjects: ["IPAS"], pupils } as unknown as Graduation);
    expect(lines).toHaveLength(7);
    expect(lines[0]).toContain("Murid 0");
    expect(lines.at(-1)).toContain("3");
  });
});

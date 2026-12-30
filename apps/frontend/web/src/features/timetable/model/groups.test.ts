import type { LessonGroup, PupilGroups, Timetable } from "@cendekia/api-client/academic";
import { describe, expect, it } from "vitest";

import { divisionsWith, draftOf } from "./groups";
import { cellsOf, elsewhere, lessonsOf, placed, teachersOf } from "./schedule";

const group = (id: string, divisionId: string, staffId: string): LessonGroup => ({
  id,
  divisionId,
  division: "Agama",
  name: id,
  classGroupId: "a",
  teachingId: "pai",
  staffId,
});
const groups = [
  group("islam", "faith", "ana"),
  group("kristen", "faith", "budi"),
  group("padus", "club", "cici"),
];
const timetable: Timetable = {
  hours: { version: 1, days: [] },
  groups,
  teaching: [
    { id: "pai", staffId: "ana", classGroupId: "a", subjectId: "s", subjectName: "Agama" },
    { id: "mtk", staffId: "dodi", classGroupId: "a", subjectId: "t", subjectName: "Matematika" },
  ],
  classes: [
    {
      classGroupId: "a",
      classGroupName: "4A",
      gradeLevelName: "Kelas 4",
      version: 1,
      lessons: [
        { weekday: 1, hour: 1, teachingId: "pai", groupId: "kristen" },
        { weekday: 1, hour: 1, teachingId: "pai", groupId: "islam" },
      ],
    },
  ],
};

describe("a divided hour", () => {
  it("holds the groups of one division, and anything else takes their place", () => {
    const both = placed(placed({}, "1-1", "islam", groups), "1-1", "kristen", groups);
    expect(both).toEqual({ "1-1": "islam kristen" });
    expect(placed(both, "1-1", "islam", groups)).toEqual({ "1-1": "kristen" });
    expect(placed(both, "1-1", "mtk", groups)).toEqual({ "1-1": "mtk" });
    expect(placed(both, "1-1", "padus", groups)).toEqual({ "1-1": "padus" });
    expect(placed({ "1-1": "mtk" }, "1-1", "islam", groups)).toEqual({ "1-1": "islam" });
  });

  it("is saved as a lesson per group, each with its own teacher", () => {
    const cells = cellsOf(timetable.classes[0]?.lessons ?? []);
    expect(cells).toEqual({ "1-1": "islam kristen" });
    expect(lessonsOf(cells, groups)).toEqual([
      { weekday: 1, hour: 1, teachingId: "pai", groupId: "islam" },
      { weekday: 1, hour: 1, teachingId: "pai", groupId: "kristen" },
    ]);
    expect([...elsewhere(timetable, "budi").keys()]).toEqual(["1-1"]);
    expect(teachersOf(timetable).map(({ id, hours }) => [id, hours])).toEqual([
      ["ana", 1],
      ["budi", 1],
    ]);
  });
});

const read: PupilGroups = {
  classGroupId: "a",
  version: 2,
  pupils: [{ id: "p1", name: "Ana" }],
  divisions: [
    {
      id: "faith",
      name: "Agama",
      withoutStudentIds: [],
      groups: [
        { id: "islam", name: "Islam", teachingId: "pai", staffId: "ana", studentIds: ["p1"] },
        { id: "kristen", name: "Kristen", teachingId: "pai", staffId: "budi", studentIds: [] },
      ],
    },
  ],
};

describe("saving divisions", () => {
  it("writes, adds and removes one and keeps the rest", () => {
    const kept = draftOf(read.divisions[0]!);
    expect(
      divisionsWith(read, "faith", { ...kept, of: { p1: "kristen" } })[0]?.groups[1],
    ).toMatchObject({
      id: "kristen",
      studentIds: ["p1"],
    });
    expect(divisionsWith(read, "faith", undefined)).toEqual([]);
    const added = divisionsWith(read, undefined, { name: " Pilihan ", groups: [], of: {} });
    expect(added.map(({ id, name }) => [id, name])).toEqual([
      ["faith", "Agama"],
      [undefined, "Pilihan"],
    ]);
  });
});

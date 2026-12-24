import type { ClassDiary, GatePupil, GateRecord } from "@cendekia/api-client/preschool";
import { describe, expect, it } from "vitest";

import { missingAspects, overlookedFirst } from "./aspects";
import { changeCount, diaryForm, noEdits, noteOf } from "./diary";
import { atSchoolFirst, gateCounts, gateState, pickupBy } from "./gate";

const record = (kind: GateRecord["kind"]): GateRecord => ({
  id: kind,
  kind,
  recordedAt: "2027-02-12T00:30:00Z",
  collectorName: "",
  relationship: "",
});
const pupil = (id: string, ...kinds: GateRecord["kind"][]): GatePupil => ({
  studentId: id,
  studentName: id,
  voided: [],
  ...Object.fromEntries(kinds.map((kind) => [kind, record(kind)])),
});

describe("the gate", () => {
  const gone = pupil("gone", "arrival", "pickup");
  const waiting = pupil("waiting");
  const here = pupil("here", "arrival");

  it("puts children who still have to be handed over first", () => {
    const pupils = [gone, waiting, here];
    expect(atSchoolFirst(pupils).map(({ studentId }) => studentId)).toEqual([
      "here",
      "waiting",
      "gone",
    ]);
    expect(gateCounts({ pupils })).toEqual({ here: 1, waiting: 1, gone: 1 });
  });

  it("counts a child as gone after a pickup, also without an arrival", () => {
    expect(gateState(pupil("a", "pickup"))).toBe("gone");
  });

  it("names a guardian or a permit, never both", () => {
    const one = { name: "Bibi", relationship: "relative" };
    expect(pickupBy("c", { ...one, permitId: "p" }, true)).toEqual({
      studentId: "c",
      permitId: "p",
      identityChecked: true,
    });
    expect(pickupBy("c", { ...one, guardianId: "g" }, false)).toEqual({
      studentId: "c",
      guardianId: "g",
      identityChecked: false,
    });
  });
});

describe("a class day", () => {
  const diary: ClassDiary = {
    classGroupId: "k",
    classGroupName: "TK A",
    day: "2027-02-12",
    today: "2027-02-12",
    activity: "Melukis",
    pupils: [
      { id: "a", name: "A" },
      { id: "b", name: "B" },
    ],
    notes: [{ studentId: "a", note: "Ceria", meal: "all" }],
    canWrite: true,
    version: 1,
  };

  it("counts what differs, not what was touched", () => {
    const back = { studentId: "a", note: "Ceria", meal: "all" as const };
    expect(changeCount(diary, noEdits)).toBe(0);
    expect(changeCount(diary, { activity: "Melukis", notes: { a: back } })).toBe(0);
    const edits = {
      activity: "Bernyanyi",
      notes: { a: { studentId: "a", note: "Ceria" }, b: { studentId: "b", note: "Tidur" } },
    };
    expect(changeCount(diary, edits)).toBe(3);
  });

  it("sends the whole day and leaves out empty notes", () => {
    const edits = { notes: { b: { studentId: "b", note: " " } } };
    expect(diaryForm(diary, edits, true)).toEqual({
      activity: "Melukis",
      send: true,
      notes: [{ studentId: "a", note: "Ceria", meal: "all" }],
    });
    expect(noteOf(diary, noEdits, "b")).toEqual({ studentId: "b", note: "" });
  });
});

describe("the six aspects", () => {
  const none = { religion: 0, pancasila: 0, motor: 0, cognitive: 0, language: 0, social: 0 };
  const seen = (id: string, counts: Partial<typeof none>) => ({
    studentId: id,
    studentName: id,
    counts: { ...none, ...counts },
  });

  it("puts an overlooked child first and names what is missing", () => {
    const often = seen("often", { motor: 2, language: 1 });
    const once = seen("once", { social: 1 });
    expect(overlookedFirst([often, once]).map(({ studentId }) => studentId)).toEqual([
      "once",
      "often",
    ]);
    expect(missingAspects(often).map(({ key }) => key)).toEqual([
      "religion",
      "pancasila",
      "cognitive",
      "social",
    ]);
  });
});

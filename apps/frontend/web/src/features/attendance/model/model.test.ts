import { describe, expect, it } from "vitest";

import {
  choiceByLetter,
  choiceOf,
  choices,
  draftOf,
  exceptionsFirst,
  fillPresent,
  isChanged,
  marksOf,
  nextChoice,
  openPupils,
  proposedBy,
  tally,
} from "./marks";
import { openFirst, recentMonths, schoolTotals, share } from "./school-day";

const pupils = [
  { id: "a", name: "Aisyah" },
  { id: "b", name: "Bima" },
  { id: "c", name: "Citra" },
];

describe("class marks", () => {
  it("sends nothing while a pupil has no mark", () => {
    expect(marksOf(pupils, { a: "hadir", b: "sakit" })).toBeNull();
    expect(openPupils(pupils, { a: "hadir", b: "sakit" })).toEqual([pupils[2]]);
  });
  it("records a late pupil as present and late", () => {
    expect(marksOf(pupils, { a: "telat", b: "izin", c: "alpa" })).toEqual([
      { studentId: "a", status: "hadir", late: true },
      { studentId: "b", status: "izin", late: false },
      { studentId: "c", status: "alpa", late: false },
    ]);
    expect(choiceOf({ status: "hadir", late: true })).toBe("telat");
  });
  it("prefers a gate time over a leave suggestion and leaves a missing tap undecided", () => {
    const arrival = { day: "2027-01-11", localTime: "06.55 WIB", late: false };
    const leave = { kind: "izin" as const, firstDay: arrival.day, lastDay: arrival.day };
    const draft = proposedBy([
      { id: "a", name: "A", arrival, leave },
      { id: "b", name: "B", arrival: { ...arrival, late: true } },
      { id: "c", name: "C" },
    ]);
    expect(draft).toEqual({ a: "hadir", b: "telat" });
    expect(marksOf(pupils, draft)).toBeNull();
    expect(marksOf(pupils, { ...draft, b: "izin", c: "sakit" })?.[1]).toEqual({
      studentId: "b",
      status: "izin",
      late: false,
    });
  });
  it("fills the rest without touching a mark already set", () => {
    const draft = fillPresent(pupils, { b: "sakit" });
    expect(draft).toEqual({ a: "hadir", b: "sakit", c: "hadir" });
    expect(tally(pupils, draft)).toEqual({ hadir: 2, telat: 0, sakit: 1, izin: 0, alpa: 0 });
  });
  it("goes round every mark and back, and reads the letter keys", () => {
    const round = [undefined, ...choices].map(nextChoice);
    expect(round).toEqual(["hadir", "sakit", "izin", "alpa", "telat", "hadir"]);
    expect(["h", "S", "i", "A", "t", "x"].map(choiceByLetter)).toEqual([...choices, undefined]);
  });
  it("starts from what guardians said, and the teacher's own mark wins", () => {
    const said = { kind: "sakit" as const, firstDay: "2027-01-11", lastDay: "2027-01-12" };
    const proposed = proposedBy([
      { id: "a", name: "A", leave: said },
      { id: "b", name: "B" },
    ]);
    expect(proposed).toEqual({ a: "sakit" });
    expect(fillPresent(pupils, proposed)).toEqual({ a: "sakit", b: "hadir", c: "hadir" });
  });
  it("puts who was away on top of a sent class, the rest in name order", () => {
    expect(
      exceptionsFirst(pupils, { a: "hadir", b: "telat", c: "alpa" }).map(({ id }) => id),
    ).toEqual(["c", "b", "a"]);
  });
  it("ignores marks of pupils who left the class", () => {
    const accepted = draftOf([{ studentId: "a", status: "hadir", late: false }]);
    expect(isChanged(pupils, { a: "hadir", gone: "alpa" }, accepted)).toBe(false);
    expect(isChanged(pupils, { a: "telat" }, accepted)).toBe(true);
  });
});

describe("the school's day", () => {
  const register = {
    submittedAt: "2027-01-11T00:12:00Z",
    corrected: false,
    hadir: 26,
    sakit: 1,
    izin: 0,
    alpa: 1,
    late: 2,
  };
  const classes = [
    { id: "1", name: "10A", register },
    { id: "2", name: "2B" },
    { id: "3", name: "2A" },
  ];
  it("adds up submitted classes and counts the open ones", () => {
    expect(schoolTotals(classes)).toEqual({
      present: 26,
      sick: 1,
      excused: 0,
      unexcused: 1,
      all: 28,
      open: 2,
    });
    expect(openFirst(classes).map(({ name }) => name)).toEqual(["2A", "2B", "10A"]);
  });
  it("never rounds an incomplete class up to 100%", () => {
    expect(share(399, 400)).toBe("99%");
    expect(share(0, 0)).toBe("–");
  });
  it("lists months across the new year", () => {
    expect(recentMonths("2027-01-11", 3)).toEqual(["2027-01", "2026-12", "2026-11"]);
  });
});

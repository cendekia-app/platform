import type { Halaqah, PupilTahfizh } from "@cendekia/api-client/tahfizh";
import { expect, test } from "vitest";

import { groupsOf } from "./groups";
import { circleOf } from "./membership";
import { isBackwards, startAt, startWith } from "./passage";
import { readFrom, readingOf } from "./reading";
import { agoText, waitedLongest } from "./standing";

const pupil = (studentName: string, heardOn?: string): PupilTahfizh => ({
  studentId: studentName,
  studentName,
  verses: 0,
  completeJuz: 0,
  readOn: { testDue: false },
  ...(heardOn && { heardOn }),
});

test("who waited longest comes first, and before them who was never heard", () => {
  const rows = [
    pupil("Baru", "2027-01-10"),
    pupil("Lama", "2027-01-02"),
    pupil("Zaid"),
    pupil("Ali"),
  ];
  expect(waitedLongest(rows).map((row) => row.studentName)).toEqual([
    "Ali",
    "Zaid",
    "Lama",
    "Baru",
  ]);
});

test.each([
  [undefined, "Belum pernah"],
  ["2027-01-11", "Hari ini"],
  ["2027-01-10", "Kemarin"],
  ["2026-12-31", "11 hari lalu"],
])("a deposit on %s reads as %s", (day, text) => {
  expect(agoText(day, "2027-01-11")).toBe(text);
});

test("the form opens where the last new deposit ended", () => {
  expect(startAt({ surah: 67, ayah: 12 })).toEqual({
    first: { surah: 67, ayah: 12 },
    last: { surah: 67, ayah: undefined },
  });
  expect(startAt(undefined).first).toEqual({ surah: 1, ayah: 1 });
  expect(startWith(78).last).toEqual({ surah: 78, ayah: undefined });
});

test("a passage does not run backwards", () => {
  expect(isBackwards({ first: { surah: 2, ayah: 5 }, last: { surah: 2, ayah: 4 } })).toBe(true);
  expect(isBackwards({ first: { surah: 3, ayah: 1 }, last: { surah: 2, ayah: 286 } })).toBe(true);
  expect(isBackwards({ first: { surah: 2, ayah: 286 }, last: { surah: 3, ayah: 1 } })).toBe(false);
});

test("reading goes on at a page of a book, and in the Quran itself after the last one", () => {
  const page = readFrom({ page: { bookId: "b1", page: 7 }, testDue: false });
  expect(readingOf({ ...page, last: 8 })).toEqual({ pages: { bookId: "b1", first: 7, last: 8 } });
  const verse = readFrom({ verse: { surah: 2, ayah: 6 }, testDue: false });
  verse.passage.last.ayah = 10;
  expect(readingOf(verse)).toEqual({
    verses: { first: { surah: 2, ayah: 6 }, last: { surah: 2, ayah: 10 } },
  });
});

const circle: Halaqah = {
  id: "h1",
  name: "Halaqah Contoh",
  staffId: "s1",
  staffName: "Guru Contoh",
  pupils: [{ id: "c1", name: "Murid Contoh" }],
  archived: false,
  version: 1,
};

test("closed circles are not offered, and classes follow the circles", () => {
  const groups = groupsOf({
    halaqahs: [{ ...circle, id: "h0", archived: true }, circle],
    classes: [{ id: "k1", name: "5A" }],
    books: [],
    today: "2027-01-11",
  });
  expect(groups.map(({ kind, id }) => [kind, id])).toEqual([
    ["halaqah", "h1"],
    ["class", "k1"],
  ]);
});

test("a pupil belongs to the circle that lists them", () => {
  expect(circleOf([circle], "c1")?.name).toBe("Halaqah Contoh");
  expect(circleOf([circle], "c2")).toBeUndefined();
});

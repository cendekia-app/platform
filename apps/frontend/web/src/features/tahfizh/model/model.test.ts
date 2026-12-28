import type { Halaqah, PupilTahfizh } from "@cendekia/api-client/tahfizh";
import { expect, test } from "vitest";

import { groupsOf } from "./groups";
import { circleOf, pickWithin } from "./membership";
import { isBackwards, startAt, startWith } from "./passage";
import { agoText, waitedLongest } from "./standing";

const pupil = (studentName: string, heardOn?: string): PupilTahfizh => ({
  studentId: studentName,
  studentName,
  verses: 0,
  completeJuz: 0,
  ...(heardOn && {
    last: {
      heardOn,
      kind: "new",
      fluency: "fluent",
      first: { surah: 1, ayah: 1 },
      last: { surah: 1, ayah: 7 },
      note: "",
    },
  }),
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
  expect(isBackwards({ surah: 2, ayah: 5 }, { surah: 2, ayah: 4 })).toBe(true);
  expect(isBackwards({ surah: 3, ayah: 1 }, { surah: 2, ayah: 286 })).toBe(true);
  expect(isBackwards({ surah: 2, ayah: 286 }, { surah: 3, ayah: 1 })).toBe(false);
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
    today: "2027-01-11",
  });
  expect(groups.map(({ kind, id }) => [kind, id])).toEqual([
    ["halaqah", "h1"],
    ["class", "k1"],
  ]);
});

test("a choice in one class keeps the pupils picked in another", () => {
  expect(pickWithin(["a", "b", "x"], ["a", "b", "c"], ["b", "c"])).toEqual(["x", "b", "c"]);
  expect(circleOf([circle], "c1")?.name).toBe("Halaqah Contoh");
  expect(circleOf([circle], "c2")).toBeUndefined();
});

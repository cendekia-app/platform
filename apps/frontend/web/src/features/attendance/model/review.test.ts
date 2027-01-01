import type { PupilRecap } from "@cendekia/api-client/attendance";
import { expect, test } from "vitest";

import { recapWorkbook } from "./recap";
import { differences } from "./review";

const pupil = (name: string, over: Partial<PupilRecap>): PupilRecap => ({
  studentId: name,
  name,
  complete: true,
  expected: 10,
  recorded: 10,
  hadir: 7,
  sakit: 2,
  izin: 1,
  alpa: 0,
  late: 0,
  missing: 0,
  held: 0,
  ...over,
});

test("an incomplete pupil has blank official totals and is listed with the reason", () => {
  const table = recapWorkbook({
    semesterId: "s",
    classGroupId: "c",
    classGroupName: "4A",
    schoolYear: "2026/2027",
    semesterNumber: 2,
    from: "2027-01-04",
    through: "2027-02-12",
    items: [
      pupil("Ani", { nisn: "0000" }),
      pupil("Budi", { complete: false, missing: 3, held: 1 }),
    ],
  });
  expect(table.rows).toEqual([
    [1, "Ani", "0000", "", 2, 1, 0],
    [2, "Budi", "", "", "", "", ""],
  ]);
  expect(table.more?.rows).toEqual([["Budi", "3 hari belum diisi, 1 hari perlu ditinjau"]]);
});

const hadir = (studentId: string) => ({ studentId, status: "hadir" as const, late: false });

test("a request shows only the marks it changes", () => {
  const pupils = [
    { id: "a", name: "Ani" },
    { id: "b", name: "Budi" },
  ];
  expect(
    differences(pupils, [hadir("a"), hadir("b")], [{ ...hadir("a"), late: true }, hadir("b")]),
  ).toEqual([{ id: "a", name: "Ani", before: "hadir", after: "telat" }]);
});

test("a replacement names the pupil who left the class, also when no other mark changes", () => {
  const pupils = [{ id: "a", name: "Ani" }];
  const departed = [{ id: "b", name: "Budi" }];
  expect(
    differences(pupils, [hadir("a"), { ...hadir("b"), status: "sakit" }], [hadir("a")], departed),
  ).toEqual([{ id: "b", name: "Budi", before: "sakit" }]);
});

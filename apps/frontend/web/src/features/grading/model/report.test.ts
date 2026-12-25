import type { ReportCard, ReportPupil } from "@cendekia/api-client/grading";
import { expect, test } from "vitest";

import {
  cardTable,
  diniyahGroups,
  fromRegister,
  parseMeasure,
  pupilGap,
  shortcomings,
  stepStates,
  subjectGroups,
} from "./report";

const pupil: ReportPupil = {
  studentId: "budi",
  name: "Budi",
  nis: "1",
  note: "Rajin membaca",
  cocurricular: "",
  activities: [],
  register: { sick: 2, excused: 1, unexcused: 0 },
};

test("the register fills in only who is still empty, and keeps the note", () => {
  const counted = { ...pupil, studentId: "sari", sick: 0, excused: 0, unexcused: 0 };
  const { register: _, ...without } = { ...pupil, studentId: "tono" };
  expect(fromRegister([pupil, counted, without])).toEqual([
    {
      studentId: "budi",
      note: "Rajin membaca",
      cocurricular: "",
      activities: [],
      sick: 2,
      excused: 1,
      unexcused: 0,
    },
  ]);
});

test("whose turn it is follows the subjects and the status", () => {
  const at = (status: "draft" | "submitted" | "published", subjectsHandedIn: number) =>
    stepStates({ status, subjects: 2, subjectsHandedIn });
  expect(at("draft", 1)).toEqual(["now", "next", "next"]);
  expect(at("draft", 2)).toEqual(["done", "now", "next"]);
  expect(at("submitted", 2)).toEqual(["done", "done", "now"]);
  expect(at("published", 2)).toEqual(["done", "done", "done"]);
});

test("a class names everything it still misses", () => {
  expect(
    shortcomings({ subjects: 3, subjectsHandedIn: 1, items: [pupil], diniyah: false }),
  ).toEqual(["2 mapel belum mengirim nilai.", "Ketidakhadiran 1 murid belum diisi."]);
  expect(
    shortcomings({ subjects: 0, subjectsHandedIn: 0, items: [], diniyah: false }),
  ).toHaveLength(1);
});

test("an MDT also asks for conduct, diligence and cleanliness", () => {
  const counted = {
    ...pupil,
    sick: 0,
    excused: 0,
    unexcused: 0,
    conduct: "A",
    diligence: "B",
  } as const;
  const complete = { ...counted, cleanliness: "K" } as const;
  const report = { subjects: 1, subjectsHandedIn: 1, items: [counted, complete], diniyah: true };
  expect(shortcomings(report)).toEqual(["Kepribadian 1 murid belum diisi."]);
  expect(shortcomings({ ...report, diniyah: false })).toEqual([]);
  expect(pupilGap(counted, { diniyah: true })).toBe("Kepribadian belum diisi");
  expect(pupilGap(complete, { diniyah: true })).toBeUndefined();
});

test("an MDT has religion and local content only", () => {
  const of = (name: string, category: "general" | "religion" | "local") =>
    ({ name, category, reporting: "score", description: "" }) as const;
  const groups = diniyahGroups([
    of("Imla", "local"),
    of("Fikih", "religion"),
    of("Hadis", "general"),
  ]);
  expect(groups.map(({ name, subjects }) => [name, ...subjects.map((s) => s.name)])).toEqual([
    ["Keagamaan", "Fikih", "Hadis"],
    ["Muatan Lokal", "Imla"],
  ]);
});

test("the card groups subjects and keeps the school's order inside a group", () => {
  const of = (name: string, category: "general" | "religion" | "elective" | "local") => ({
    name,
    category,
    reporting: "score" as const,
    description: "",
  });
  const names = subjectGroups([
    of("Koding", "elective"),
    of("PAI", "religion"),
    of("Bahasa Daerah", "local"),
    of("Matematika", "general"),
  ]).map(({ name, subjects }) => [name(), ...subjects.map((s) => s.name)]);
  expect(names).toEqual([
    ["Kelompok Umum", "PAI", "Matematika"],
    ["Kelompok Pilihan", "Koding"],
    ["Muatan Lokal", "Bahasa Daerah"],
  ]);
  expect(subjectGroups([of("Matematika", "general")])).toHaveLength(1);
});

test("the export has one row per pupil and subject", () => {
  const content = {
    nis: "1",
    nisn: "0012345678",
    name: "Budi",
    className: "4A",
    subjects: [
      { name: "Matematika", reporting: "score", score: 80, description: "Baik." },
      { name: "Pramuka", reporting: "narrative", description: "Aktif." },
    ],
  };
  const { rows } = cardTable([{ content } as ReportCard]);
  expect(rows).toEqual([
    ["1", "0012345678", "Budi", "4A", "Matematika", 80, "", "Baik."],
    ["1", "0012345678", "Budi", "4A", "Pramuka", "", "", "Aktif."],
  ]);
});

test("a measure takes a comma", () => {
  expect(parseMeasure("120,5")).toBe(120.5);
  expect(parseMeasure("")).toBeUndefined();
  expect(parseMeasure("12o")).toBeNaN();
});

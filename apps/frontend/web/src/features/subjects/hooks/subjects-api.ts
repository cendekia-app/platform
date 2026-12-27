import {
  addSubjectPreset,
  createSubject,
  listSubjects,
  listTeaching,
  saveClassTeaching,
  updateSubject,
  type ClassTeaching,
  type NewSubject,
  type Subject,
  type SubjectChange,
  type Subjects,
  type TeachingList,
  type TeachingPost,
} from "@cendekia/api-client/academic";
import { listStaff } from "@cendekia/api-client/people";
import { listSchoolYears, type SchoolYear } from "@cendekia/api-client/roster";

import { json, ok } from "~/api/desk-requests";
import { readAll } from "~/api/savings-accounts";

const at = (unit: string, version: number) => ({
  headers: { "X-Unit-ID": unit, "If-Match": `"${version}"` },
});

export const keys = {
  subjects: (unit: string) => ["academic", unit, "subjects"],
  teaching: (unit: string, year: string | undefined) => ["academic", unit, "teaching", year],
};

export const subjectsApi = {
  list: async (unit: string) => (await ok<Subjects>(listSubjects(json(unit)))).items,
  preset: async (unit: string) => (await ok<Subjects>(addSubjectPreset(json(unit)))).items,
  add: (unit: string, body: NewSubject) => ok<Subject>(createSubject(body, json(unit))),
  change: (unit: string, row: Subject, body: SubjectChange) =>
    ok<Subject>(updateSubject(row.id, body, at(unit, row.version))),

  years: async (unit: string) =>
    (
      await readAll<SchoolYear>((page) => listSchoolYears({ limit: 100, ...page }, json(unit)))
    ).toSorted((a, b) => b.startsOn.localeCompare(a.startsOn)),
  teaching: async (unit: string, schoolYearId: string) =>
    (await ok<TeachingList>(listTeaching({ schoolYearId }, json(unit)))).items,
  saveTeaching: (unit: string, schoolYearId: string, row: ClassTeaching, items: TeachingPost[]) =>
    ok<ClassTeaching>(
      saveClassTeaching(row.classGroupId, { schoolYearId, items }, at(unit, row.version)),
    ),
  /** Everyone who works here now; a principal or an administrator may teach as well. */
  staff: async (unit: string) =>
    (
      await readAll<{ id: string; fullName: string }>((page) =>
        listStaff({ limit: 100, ...page }, json(unit)),
      )
    )
      .map(({ id, fullName }) => ({ id, name: fullName }))
      .toSorted((a, b) => a.name.localeCompare(b.name, "id")),
};

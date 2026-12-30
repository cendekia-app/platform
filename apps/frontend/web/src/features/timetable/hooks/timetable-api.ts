import {
  getLessonCover,
  saveLessonCover,
  type CoverDay,
  type CoverForm,
  getPupilGroups,
  getTeachingLoad,
  getTimetable,
  savePupilGroups,
  saveClassTimetable,
  saveJournal,
  saveLessonHours,
  type ClassTimetable,
  type JournalEntry,
  type JournalForm,
  type JournalLesson,
  type LessonHours,
  type LessonPost,
  type PupilGroups,
  type PupilGroupsForm,
  type SchoolDayForm,
  type TeachingLoad,
  type Timetable,
} from "@cendekia/api-client/academic";
import { listStaff } from "@cendekia/api-client/people";
import { useQuery } from "@tanstack/react-query";

import { json, ok } from "~/api/desk-requests";
import { readAll } from "~/api/savings-accounts";
import { atVersion } from "~/api/unit-requests";

export const keys = {
  timetable: (unit: string, year: string | undefined) => ["academic", unit, "timetable", year],
  groups: (unit: string, classGroupId: string | undefined) => [
    "academic",
    unit,
    "groups",
    classGroupId,
  ],
  load: (unit: string, year: string | undefined, day: string) => [
    "academic",
    unit,
    "load",
    year,
    day,
  ],
  staff: (unit: string) => ["people", unit, "teaching-staff"],
};

export const timetableApi = {
  cover: (unit: string, year: string, day: string) =>
    ok<CoverDay>(getLessonCover(year, day, json(unit))),
  saveCover: (unit: string, year: string, version: number, body: CoverForm) =>
    ok<CoverDay>(saveLessonCover(year, body.slot.day, body, atVersion(unit, version))),
  read: (unit: string, year: string) => ok<Timetable>(getTimetable(year, json(unit))),
  saveHours: (unit: string, year: string, version: number, days: SchoolDayForm[]) =>
    ok<LessonHours>(saveLessonHours(year, { days }, atVersion(unit, version))),
  saveClass: (unit: string, schoolYearId: string, row: ClassTimetable, lessons: LessonPost[]) =>
    ok<ClassTimetable>(
      saveClassTimetable(row.classGroupId, { schoolYearId, lessons }, atVersion(unit, row.version)),
    ),
  groups: (unit: string, classGroupId: string, schoolYearId: string) =>
    ok<PupilGroups>(getPupilGroups(classGroupId, { schoolYearId }, json(unit))),
  saveGroups: (unit: string, read: PupilGroups, body: PupilGroupsForm) =>
    ok<PupilGroups>(savePupilGroups(read.classGroupId, body, atVersion(unit, read.version))),
  load: (unit: string, year: string, on: string) =>
    ok<TeachingLoad>(getTeachingLoad(year, { on }, json(unit))),
  /** Everyone who works here now; any of them may take a group. */
  staff: async (unit: string) =>
    (
      await readAll<{ id: string; fullName: string }>((page) =>
        listStaff({ limit: 100, includeEnded: false, ...page }, json(unit)),
      )
    )
      .map(({ id, fullName }) => ({ id, name: fullName }))
      .toSorted((a, b) => a.name.localeCompare(b.name, "id")),
  write: (unit: string, lesson: JournalLesson, body: JournalForm) =>
    ok<JournalEntry>(
      saveJournal(
        lesson.teachingId,
        lesson.day,
        lesson.firstHour,
        body,
        lesson.groupId ? { groupId: lesson.groupId } : undefined,
        atVersion(unit, lesson.entry?.version ?? 0),
      ),
    ),
};

export function useTimetable(unit: string, year: string | undefined) {
  return useQuery({
    queryKey: keys.timetable(unit, year),
    queryFn: () => timetableApi.read(unit, year ?? ""),
    enabled: !!year,
  });
}

export function usePupilGroups(
  unit: string,
  classGroupId: string | undefined,
  year: string | undefined,
) {
  return useQuery({
    queryKey: keys.groups(unit, classGroupId),
    queryFn: () => timetableApi.groups(unit, classGroupId ?? "", year ?? ""),
    enabled: !!classGroupId && !!year,
  });
}

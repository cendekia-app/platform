import {
  getTimetable,
  saveClassTimetable,
  saveJournal,
  saveLessonHours,
  type ClassTimetable,
  type JournalEntry,
  type JournalForm,
  type JournalLesson,
  type LessonHours,
  type LessonPost,
  type SchoolDayForm,
  type Timetable,
} from "@cendekia/api-client/academic";
import { useQuery } from "@tanstack/react-query";

import { json, ok } from "~/api/desk-requests";

const at = (unit: string, version: number) => ({
  headers: { "X-Unit-ID": unit, "If-Match": `"${version}"` },
});

export const keys = {
  timetable: (unit: string, year: string | undefined) => ["academic", unit, "timetable", year],
};

export const timetableApi = {
  read: (unit: string, year: string) => ok<Timetable>(getTimetable(year, json(unit))),
  saveHours: (unit: string, year: string, version: number, days: SchoolDayForm[]) =>
    ok<LessonHours>(saveLessonHours(year, { days }, at(unit, version))),
  saveClass: (unit: string, schoolYearId: string, row: ClassTimetable, lessons: LessonPost[]) =>
    ok<ClassTimetable>(
      saveClassTimetable(row.classGroupId, { schoolYearId, lessons }, at(unit, row.version)),
    ),
  write: (unit: string, lesson: JournalLesson, body: JournalForm) =>
    ok<JournalEntry>(
      saveJournal(
        lesson.teachingId,
        lesson.day,
        lesson.firstHour,
        body,
        at(unit, lesson.entry?.version ?? 0),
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

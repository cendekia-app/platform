import {
  getTimetable,
  listJournal,
  saveClassTimetable,
  saveJournal,
  saveLessonHours,
  type ClassTimetable,
  type JournalEntry,
  type JournalForm,
  type JournalLesson,
  type JournalWeek,
  type LessonHours,
  type LessonPost,
  type SchoolDayForm,
  type Timetable,
} from "@cendekia/api-client/academic";
import { useQuery } from "@tanstack/react-query";

import { json, ok } from "~/api/desk-requests";
import { readSchoolYears } from "~/api/school-years";

const at = (unit: string, version: number) => ({
  headers: { "X-Unit-ID": unit, "If-Match": `"${version}"` },
});

export const keys = {
  years: (unit: string) => ["academic", unit, "years"],
  timetable: (unit: string, year: string | undefined) => ["academic", unit, "timetable", year],
  journal: (unit: string, year: string | undefined, from: string) => [
    "academic",
    unit,
    "journal",
    year,
    from,
  ],
};

export const timetableApi = {
  read: (unit: string, year: string) => ok<Timetable>(getTimetable(year, json(unit))),
  saveHours: (unit: string, year: string, version: number, days: SchoolDayForm[]) =>
    ok<LessonHours>(saveLessonHours(year, { days }, at(unit, version))),
  saveClass: (unit: string, schoolYearId: string, row: ClassTimetable, lessons: LessonPost[]) =>
    ok<ClassTimetable>(
      saveClassTimetable(row.classGroupId, { schoolYearId, lessons }, at(unit, row.version)),
    ),
  journal: (unit: string, schoolYearId: string, from: string, to: string) =>
    ok<JournalWeek>(listJournal({ schoolYearId, from, to }, json(unit))),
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

/** The school years, and the one the page is about: the one asked for, else the current one. */
export function useSchoolYear(unit: string, asked: string | null) {
  const query = useQuery({
    queryKey: keys.years(unit),
    queryFn: () => readSchoolYears(unit),
    staleTime: 5 * 60_000,
  });
  const items = query.data ?? [];
  const year =
    items.find(({ id }) => id === asked) ??
    items.find(({ status }) => status === "active") ??
    items[0];
  return { query, items, year };
}

export function useTimetable(unit: string, year: string | undefined) {
  return useQuery({
    queryKey: keys.timetable(unit, year),
    queryFn: () => timetableApi.read(unit, year ?? ""),
    enabled: !!year,
  });
}

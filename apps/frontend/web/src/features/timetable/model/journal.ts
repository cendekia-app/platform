import type { JournalLesson, JournalWeek } from "@cendekia/api-client/academic";

import { isSchoolDay } from "~/lib/week";

/** A lesson that should have a journal by now. A day the school was closed asks for none. */
const due = (item: JournalLesson, week: JournalWeek) =>
  item.planned && item.day <= week.today && isSchoolDay(week, item.day);

export const missing = (item: JournalLesson, week: JournalWeek) => due(item, week) && !item.entry;

export const canWriteOn = (item: JournalLesson, week: JournalWeek) =>
  item.staffId === week.staffId && item.day <= week.today && item.day >= week.writeFrom;

/** Lessons to show, per day. A closed day only shows what was written anyway. */
export function byDay(items: readonly JournalLesson[], week: JournalWeek) {
  const days = new Map<string, JournalLesson[]>();
  for (const item of items) {
    if (!item.entry && !isSchoolDay(week, item.day)) continue;
    days.set(item.day, [...(days.get(item.day) ?? []), item]);
  }
  return [...days].map(([on, lessons]) => ({ on, lessons }));
}

export type TeacherWeek = {
  staffId: string;
  name?: string | undefined;
  due: number;
  written: number;
  missing: number;
};

/** What each teacher has written this week, those with the most left to do first. */
export function perTeacher(week: JournalWeek): TeacherWeek[] {
  const rows = new Map<string, TeacherWeek>();
  for (const item of week.items) {
    const row = rows.get(item.staffId) ?? {
      staffId: item.staffId,
      name: item.staffName,
      due: 0,
      written: 0,
      missing: 0,
    };
    if (item.entry) row.written += 1;
    if (item.entry || due(item, week)) row.due += 1;
    if (missing(item, week)) row.missing += 1;
    rows.set(item.staffId, row);
  }
  return [...rows.values()].toSorted(
    (a, b) => b.missing - a.missing || (a.name ?? "").localeCompare(b.name ?? "", "id"),
  );
}

/** What the reader teaches: today's lessons, and how many of this week's still ask for a journal. Nothing for who does not teach. */
export function ownWeek(week: JournalWeek) {
  const own = week.items.filter(({ staffId }) => staffId === week.staffId);
  if (own.length === 0) return undefined;
  return {
    lessons: byDay(own, week).find(({ on }) => on === week.today)?.lessons ?? [],
    left: own.filter((item) => missing(item, week)).length,
  };
}

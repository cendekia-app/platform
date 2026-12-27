import type { JournalLesson, JournalWeek } from "@cendekia/api-client/academic";

const day = 86_400_000;
export const addDays = (iso: string, count: number) =>
  new Date(Date.parse(`${iso}T00:00:00Z`) + count * day).toISOString().slice(0, 10);

const range = new Intl.DateTimeFormat("id-ID", {
  day: "numeric",
  month: "short",
  year: "numeric",
  timeZone: "UTC",
});
/** "8–14 Feb 2027". */
export const weekName = (from: string, to: string) =>
  range.formatRange(new Date(from), new Date(to));

/** The Monday of a day's week. */
export const mondayOf = (iso: string) =>
  addDays(iso, -((new Date(`${iso}T00:00:00Z`).getUTCDay() + 6) % 7));

export const validDay = (value: string | null): value is string =>
  !!value && /^\d{4}-\d{2}-\d{2}$/.test(value) && !Number.isNaN(Date.parse(`${value}T00:00:00Z`));

type Year = { id: string; startsOn: string; endsOn: string };
/** The part of a week inside each school year it touches, earliest first. */
export const weekParts = (years: readonly Year[], from: string, to: string) =>
  years
    .filter(({ startsOn, endsOn }) => startsOn <= to && endsOn >= from)
    .map(({ id, startsOn, endsOn }) => ({
      year: id,
      from: startsOn > from ? startsOn : from,
      to: endsOn < to ? endsOn : to,
    }))
    .toSorted((a, b) => a.from.localeCompare(b.from));

/** One week from its parts; a week outside every school year is empty. */
export const joinWeek = (parts: readonly JournalWeek[], today: string): JournalWeek => ({
  ...(parts[0] ?? { scope: "own", today, writeFrom: today }),
  items: parts.flatMap(({ items }) => items),
  calendarConfirmed: parts.some((part) => part.calendarConfirmed),
  // A part without a confirmed calendar keeps all its lessons beside one that has it.
  schoolDays: parts.flatMap((part) =>
    part.calendarConfirmed ? part.schoolDays : part.items.map(({ day: on }) => on),
  ),
});

const open = (week: JournalWeek, on: string) =>
  !week.calendarConfirmed || week.schoolDays.includes(on);

/** A lesson that should have a journal by now. A day the school was closed asks for none. */
const due = (item: JournalLesson, week: JournalWeek) =>
  item.planned && item.day <= week.today && open(week, item.day);

export const missing = (item: JournalLesson, week: JournalWeek) => due(item, week) && !item.entry;

export const canWriteOn = (item: JournalLesson, week: JournalWeek) =>
  item.staffId === week.staffId && item.day <= week.today && item.day >= week.writeFrom;

/** Lessons to show, per day. A closed day only shows what was written anyway. */
export function byDay(items: readonly JournalLesson[], week: JournalWeek) {
  const days = new Map<string, JournalLesson[]>();
  for (const item of items) {
    if (!item.entry && !open(week, item.day)) continue;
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

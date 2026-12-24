import type {
  ClassTimetable,
  LessonHour,
  LessonPost,
  TaughtSubject,
  Timetable,
} from "@cendekia/api-client/academic";
import { m } from "@cendekia/i18n/messages";

/** Teaching IDs by lesson hour of the week. */
export type Cells = Readonly<Record<string, string>>;

export const slot = (weekday: number, hour: number) => `${weekday}-${hour}`;

export const cellsOf = (lessons: readonly LessonPost[]): Cells =>
  Object.fromEntries(lessons.map((l) => [slot(l.weekday, l.hour), l.teachingId]));

export const lessonsOf = (cells: Cells): LessonPost[] =>
  Object.entries(cells).map(([key, teachingId]) => {
    const [weekday = 0, hour = 0] = key.split("-").map(Number);
    return { weekday, hour, teachingId };
  });

/** Puts a subject in an hour; the same subject again takes it out. */
export function placed(cells: Cells, key: string, teachingId: string): Cells {
  const { [key]: now, ...rest } = cells;
  return now === teachingId || !teachingId ? rest : { ...rest, [key]: teachingId };
}

export const sameCells = (a: Cells, b: Cells) => {
  const keys = Object.keys(a);
  return keys.length === Object.keys(b).length && keys.every((key) => a[key] === b[key]);
};

/** Hours a week per teaching. */
export function hoursPer(cells: Cells) {
  const out = new Map<string, number>();
  for (const id of Object.values(cells)) out.set(id, (out.get(id) ?? 0) + 1);
  return out;
}

const taught = (timetable: Timetable) => new Map(timetable.teaching.map((t) => [t.id, t]));

/** Where a teacher already is, by lesson hour, leaving out one class. */
export function elsewhere(timetable: Timetable, staffId: string, exceptClass?: string) {
  const subjects = taught(timetable);
  const out = new Map<string, { row: ClassTimetable; subject: TaughtSubject }[]>();
  for (const row of timetable.classes) {
    if (row.classGroupId === exceptClass) continue;
    for (const lesson of row.lessons) {
      const subject = subjects.get(lesson.teachingId);
      if (subject?.staffId !== staffId) continue;
      const key = slot(lesson.weekday, lesson.hour);
      out.set(key, [...(out.get(key) ?? []), { row, subject }]);
    }
  }
  return out;
}

/** Everyone with a lesson, by name. */
export function teachersOf(timetable: Timetable) {
  const subjects = taught(timetable);
  const hours = new Map<string, { id: string; name?: string | undefined; hours: number }>();
  for (const { teachingId } of timetable.classes.flatMap(({ lessons }) => lessons)) {
    const subject = subjects.get(teachingId);
    if (!subject) continue;
    const person = hours.get(subject.staffId) ?? {
      id: subject.staffId,
      name: subject.staffName,
      hours: 0,
    };
    person.hours += 1;
    hours.set(subject.staffId, person);
  }
  return [...hours.values()].toSorted((a, b) => (a.name ?? "").localeCompare(b.name ?? "", "id"));
}

export type Lesson = LessonHour & { number: number };
export const lessonsIn = (hours: readonly LessonHour[]) =>
  hours.filter((h): h is Lesson => h.number !== undefined);

/** The lesson numbers of the week with the time most days share, for the side of the grid. */
export function gridRows(timetable: Timetable) {
  const days = timetable.hours.days;
  const count = Math.max(0, ...days.map(({ hours }) => lessonsIn(hours).length));
  return Array.from({ length: count }, (_, i) => {
    const times = days.flatMap(({ hours }) => lessonsIn(hours).filter((h) => h.number === i + 1));
    const seen = new Map<string, number>();
    for (const { startsAt } of times) seen.set(startsAt, (seen.get(startsAt) ?? 0) + 1);
    const usual = times.toSorted(
      (a, b) => (seen.get(b.startsAt) ?? 0) - (seen.get(a.startsAt) ?? 0),
    )[0];
    return { number: i + 1, startsAt: usual?.startsAt ?? "", endsAt: usual?.endsAt ?? "" };
  });
}

/** A lesson at a time other than the usual one shows its own. */
export const ownTime = (hour: Lesson, row: { startsAt: string; endsAt: string }) =>
  hour.startsAt !== row.startsAt || hour.endsAt !== row.endsAt;

const tones = ["blue", "teal", "amber", "violet", "pink", "green", "orange"] as const;
export type Tone = (typeof tones)[number];
/** The same subject keeps its colour in every class and for every teacher. */
export function toneBySubject(timetable: Timetable) {
  const ids = [...new Set(timetable.teaching.map(({ subjectId }) => subjectId))].toSorted();
  return new Map(ids.map((id, i) => [id, tones[i % tones.length] ?? "blue"]));
}

export type Tile = { title: string; sub: string; tone: Tone };
export type WeekSheet = { key: string; name: string; tiles: ReadonlyMap<string, Tile> };

/** What a class has in each hour. */
export function classSheet(timetable: Timetable, row: ClassTimetable): WeekSheet {
  const subjects = taught(timetable);
  const colours = toneBySubject(timetable);
  const tiles = new Map<string, Tile>();
  for (const { weekday, hour, teachingId } of row.lessons) {
    const subject = subjects.get(teachingId);
    if (subject)
      tiles.set(slot(weekday, hour), {
        title: subject.subjectName,
        sub: subject.staffName ?? m.tch_gone(),
        tone: colours.get(subject.subjectId) ?? "blue",
      });
  }
  return { key: row.classGroupId, name: row.classGroupName, tiles };
}

/** Which class a teacher has in each hour. */
export function teacherSheet(
  timetable: Timetable,
  teacher: { id: string; name?: string | undefined },
): WeekSheet {
  const colours = toneBySubject(timetable);
  const tiles = new Map<string, Tile>();
  for (const [key, [first]] of elsewhere(timetable, teacher.id))
    if (first)
      tiles.set(key, {
        title: first.row.classGroupName,
        sub: first.subject.subjectName,
        tone: colours.get(first.subject.subjectId) ?? "blue",
      });
  return { key: teacher.id, name: teacher.name ?? m.tch_gone(), tiles };
}

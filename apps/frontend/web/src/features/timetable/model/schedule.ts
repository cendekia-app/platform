import type {
  ClassTimetable,
  LessonGroup,
  LessonHour,
  LessonPost,
  Timetable,
} from "@cendekia/api-client/academic";
import { m } from "@cendekia/i18n/messages";

/** What is in each lesson hour of the week: a teaching ID, or the group IDs of one divided hour with spaces between. */
export type Cells = Readonly<Record<string, string>>;

export const slot = (weekday: number, hour: number) => `${weekday}-${hour}`;

/** A lesson names its group, else the whole class's subject. */
export const keyOf = (lesson: Pick<LessonPost, "teachingId" | "groupId">) =>
  lesson.groupId ?? lesson.teachingId;

export const keysIn = (cell: string | undefined) => (cell ? cell.split(" ") : []);

export function cellsOf(lessons: readonly LessonPost[]): Cells {
  const cells: Record<string, string> = {};
  for (const lesson of lessons) {
    const key = slot(lesson.weekday, lesson.hour);
    cells[key] = [...keysIn(cells[key]), keyOf(lesson)].toSorted().join(" ");
  }
  return cells;
}

export const lessonsOf = (cells: Cells, groups: readonly LessonGroup[] = []): LessonPost[] => {
  const grouped = new Map(groups.map((g) => [g.id, g]));
  return Object.entries(cells).flatMap(([at, cell]) => {
    const [weekday = 0, hour = 0] = at.split("-").map(Number);
    return keysIn(cell).map((key) => {
      const group = grouped.get(key);
      return group
        ? { weekday, hour, teachingId: group.teachingId, groupId: key }
        : { weekday, hour, teachingId: key };
    });
  });
};

/**
 * Puts a subject or a group in an hour; the same one again takes it out. Groups of one division share an hour, anything
 * else takes its place.
 */
export function placed(
  cells: Cells,
  at: string,
  key: string,
  groups: readonly LessonGroup[] = [],
): Cells {
  const { [at]: now, ...rest } = cells;
  const held = keysIn(now);
  const division = (id: string) => groups.find((g) => g.id === id)?.divisionId;
  const own = division(key);
  const next = held.includes(key)
    ? held.filter((other) => other !== key)
    : own && held.every((other) => division(other) === own)
      ? [...held, key]
      : [key];
  return key && next.length ? { ...rest, [at]: next.toSorted().join(" ") } : rest;
}

export const sameCells = (a: Cells, b: Cells) => {
  const keys = Object.keys(a);
  return keys.length === Object.keys(b).length && keys.every((key) => a[key] === b[key]);
};

/** Hours a week per subject or group. */
export function hoursPer(cells: Cells) {
  const out = new Map<string, number>();
  for (const key of Object.values(cells).flatMap(keysIn)) out.set(key, (out.get(key) ?? 0) + 1);
  return out;
}

/** A subject of the whole class, or one group of it, as a lesson hour shows it. */
export type Item = {
  key: string;
  classGroupId: string;
  subjectId: string;
  subjectName: string;
  /** The subject, with the group after it. */
  title: string;
  group?: LessonGroup;
  staffId: string;
  staffName?: string | undefined;
};

export function itemsOf(timetable: Timetable): ReadonlyMap<string, Item> {
  const subjects = new Map(timetable.teaching.map((t) => [t.id, t]));
  const items = new Map<string, Item>(
    timetable.teaching.map((t) => [t.id, { ...t, key: t.id, title: t.subjectName }]),
  );
  for (const group of timetable.groups) {
    const subject = subjects.get(group.teachingId);
    if (subject)
      items.set(group.id, {
        key: group.id,
        classGroupId: group.classGroupId,
        subjectId: subject.subjectId,
        subjectName: subject.subjectName,
        title: `${subject.subjectName} · ${group.name}`,
        group,
        staffId: group.staffId,
        staffName: group.staffName,
      });
  }
  return items;
}

/** Where a teacher already is, by lesson hour, leaving out one class. */
export function elsewhere(timetable: Timetable, staffId: string, exceptClass?: string) {
  const items = itemsOf(timetable);
  const out = new Map<string, { row: ClassTimetable; item: Item }[]>();
  for (const row of timetable.classes) {
    if (row.classGroupId === exceptClass) continue;
    for (const lesson of row.lessons) {
      const item = items.get(keyOf(lesson));
      if (item?.staffId !== staffId) continue;
      const key = slot(lesson.weekday, lesson.hour);
      out.set(key, [...(out.get(key) ?? []), { row, item }]);
    }
  }
  return out;
}

/** Everyone with a lesson, by name. */
export function teachersOf(timetable: Timetable) {
  const items = itemsOf(timetable);
  const hours = new Map<string, { id: string; name?: string | undefined; hours: number }>();
  for (const lesson of timetable.classes.flatMap(({ lessons }) => lessons)) {
    const item = items.get(keyOf(lesson));
    if (!item) continue;
    const person = hours.get(item.staffId) ?? { id: item.staffId, name: item.staffName, hours: 0 };
    person.hours += 1;
    hours.set(item.staffId, person);
  }
  return [...hours.values()].toSorted(
    (a, b) => (a.name ?? "").localeCompare(b.name ?? "", "id") || a.id.localeCompare(b.id),
  );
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
/** A divided hour has one tile per group. */
export type Tiles = ReadonlyMap<string, readonly Tile[]>;
export type WeekSheet = { key: string; name: string; tiles: Tiles };

/** The tiles of a class's hours, groups by name. */
export function tilesOf(timetable: Timetable, cells: Cells, lessons: LessonPost[] = []): Tiles {
  const items = itemsOf(timetable);
  const colours = toneBySubject(timetable);
  return new Map(
    Object.entries(cells).map(([at, cell]) => [
      at,
      keysIn(cell)
        .flatMap((key) => items.get(key) ?? [])
        .toSorted((a, b) => a.title.localeCompare(b.title, "id"))
        .map((item) => ({
          title: item.title,
          sub: [item.staffName ?? m.tch_gone(), roomAt(lessons, item.key, at)]
            .filter(Boolean)
            .join(" · "),
          tone: colours.get(item.subjectId) ?? "blue",
        })),
    ]),
  );
}

const roomAt = (lessons: LessonPost[], key: string, at: string) =>
  lessons.find((l) => keyOf(l) === key && slot(l.weekday, l.hour) === at)?.room;

export function assignRooms(
  lessons: LessonPost[],
  row: ClassTimetable,
  rooms: Record<string, string>,
) {
  return lessons.map((lesson) => {
    const at = slot(lesson.weekday, lesson.hour);
    const key = keyOf(lesson);
    const room = rooms[at + "-" + key] ?? roomAt(row.lessons, key, at) ?? "";
    return { ...lesson, room };
  });
}

/** What a class has in each hour. */
export function classSheet(timetable: Timetable, row: ClassTimetable): WeekSheet {
  return {
    key: row.classGroupId,
    name: row.classGroupName,
    tiles: tilesOf(timetable, cellsOf(row.lessons), row.lessons),
  };
}

/** Which class a teacher has in each hour. */
export function teacherSheet(
  timetable: Timetable,
  teacher: { id: string; name?: string | undefined },
): WeekSheet {
  const colours = toneBySubject(timetable);
  const tiles = new Map<string, Tile[]>();
  for (const [key, held] of elsewhere(timetable, teacher.id))
    tiles.set(
      key,
      held.map(({ row, item }) => ({
        title: row.classGroupName,
        sub: [item.title, roomAt(row.lessons, item.key, key)].filter(Boolean).join(" · "),
        tone: colours.get(item.subjectId) ?? "blue",
      })),
    );
  return { key: teacher.id, name: teacher.name ?? m.tch_gone(), tiles };
}

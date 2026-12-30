import type {
  ClassTeaching,
  CoverBlock,
  CoverForm,
  CoverSlot,
  JournalForm,
  JournalLesson,
  LessonHoursForm,
  LessonPost,
  PupilGroups,
  PupilGroupsForm,
  TeacherLoad,
  Timetable,
  TimetableForm,
} from "@cendekia/api-client/academic";
import { http, HttpResponse } from "msw";

import { toMinutes, toTime } from "~/features/timetable/model/hours";
import { elsewhere, itemsOf, keyOf, slot } from "~/features/timetable/model/schedule";
import { addDays, mondayOf } from "~/lib/week";

import { demoClassPupils, demoTeaching } from "./grading";

// A synthetic week for mock mode. The server keeps the real rules; this only repeats the ones a screen shows.
type Written = JournalForm & { version: number };
type State = {
  hours: Timetable["hours"];
  lessons: Map<string, { version: number; items: LessonPost[] }>;
  journal: Map<string, Written>;
  cover: Map<string, CoverForm & { version: number }>;
  groups: Map<string, PupilGroups>;
};
const units = new Map<string, State>();
const base = "*/api/v1/academic";

function day(weekday: number, plan: readonly (number | string)[]) {
  let at = toMinutes("07:00");
  let number = 0;
  return {
    weekday,
    hours: plan.map((row) => {
      const from = at;
      at += typeof row === "number" ? row : 20;
      const time = { startsAt: toTime(from), endsAt: toTime(at) };
      return typeof row === "number" ? { ...time, number: (number += 1) } : { ...time, label: row };
    }),
  };
}

const long = [35, 35, 35, "Istirahat", 35, 35, 35];
const friday = [30, 30, "Istirahat", 30, 30];

function usual(classes: readonly ClassTeaching[]): State {
  const state: State = {
    hours: {
      version: 1,
      days: [1, 2, 3, 4, 5].map((weekday) => day(weekday, weekday === 5 ? friday : long)),
    },
    lessons: new Map(),
    groups: new Map(),
    journal: new Map(),
    cover: new Map(),
  };
  const taken = new Set<string>();
  for (const [offset, row] of classes.entries()) {
    const items: LessonPost[] = [];
    let next = offset * 3;
    for (const { weekday, hours } of state.hours.days)
      for (const { number } of hours) {
        if (!number || !row.items.length) continue;
        for (let tried = 0; tried < row.items.length; tried += 1) {
          const post = row.items[(next + tried) % row.items.length];
          const key = `${post?.staffId}-${slot(weekday, number)}`;
          if (!post || taken.has(key)) continue;
          taken.add(key);
          items.push({ weekday, hour: number, teachingId: post.id });
          // Two hours of a subject follow each other.
          if (number % 2 === 0) next += 1;
          break;
        }
      }
    state.lessons.set(row.classGroupId, { version: 1, items });
  }
  return state;
}

function open(request: Request) {
  const classes = demoTeaching(request);
  const unit = request.headers.get("X-Unit-ID") ?? "";
  const state = units.get(unit) ?? usual(classes);
  units.set(unit, state);
  const teaching = classes.flatMap((c) =>
    c.items.map((item) => Object.assign({ classGroupId: c.classGroupId }, item)),
  );
  const timetable: Timetable = {
    groups: [...state.groups.values()].flatMap(({ classGroupId, divisions }) =>
      divisions.flatMap((division) =>
        division.groups.map(({ id, name, staffId, staffName, teachingId }) => ({
          id,
          name,
          staffId,
          teachingId,
          classGroupId,
          division: division.name,
          divisionId: division.id,
          ...(staffName ? { staffName } : {}),
        })),
      ),
    ),
    hours: state.hours,
    teaching,
    classes: classes.map(({ classGroupId, classGroupName, gradeLevelName }) => ({
      classGroupId,
      classGroupName,
      gradeLevelName,
      version: state.lessons.get(classGroupId)?.version ?? 0,
      lessons: state.lessons.get(classGroupId)?.items ?? [],
    })),
    ...(teaching[0] ? { staffId: teaching[0].staffId } : {}),
  };
  return { state, timetable };
}

const refusal = (type: string, title: string) =>
  HttpResponse.json(
    { type: `https://cendekia.app/problems/${type}`, title, status: 409 },
    { status: 409, headers: { "Content-Type": "application/problem+json" } },
  );

const today = () => new Date(Date.now() + 7 * 3_600_000).toISOString().slice(0, 10);

/** Every planned lesson of the days, hours in a row of one subject joined. */
function lessonsOn(timetable: Timetable, days: readonly string[]) {
  const subjects = itemsOf(timetable);
  const items: JournalLesson[] = [];
  for (const on of days)
    for (const row of timetable.classes)
      for (const { weekday, hour, teachingId, groupId } of row.lessons) {
        const subject = subjects.get(groupId ?? teachingId);
        const last = items.at(-1);
        if (weekday !== (new Date(on).getUTCDay() || 7) || !subject) continue;
        if (
          last?.day === on &&
          last.teachingId === teachingId &&
          last.groupId === groupId &&
          last.lastHour === hour - 1
        ) {
          last.lastHour = hour;
          continue;
        }
        items.push({
          day: on,
          firstHour: hour,
          ...(subject.group ? { groupId: subject.group.id, groupName: subject.group.name } : {}),
          lastHour: hour,
          teachingId,
          classGroupId: row.classGroupId,
          classGroupName: row.classGroupName,
          subjectName: subject.subjectName,
          staffId: subject.staffId,
          ...(subject.staffName ? { staffName: subject.staffName } : {}),
          planned: true,
        });
      }
  return items;
}

const coverKey = (l: Pick<CoverSlot, "teachingId" | "day" | "firstHour" | "groupId">) =>
  [l.teachingId, l.day, l.firstHour, l.groupId].join("/");

function editable(state: State, lesson: CoverSlot) {
  return lesson.day >= today() && !state.journal.has(coverKey(lesson));
}

function canUndo(state: State, saved?: CoverForm) {
  return (
    !!saved?.partner &&
    saved.status === "swap" &&
    editable(state, saved.slot) &&
    editable(state, saved.partner)
  );
}

function demoCover(request: Request, on: string) {
  const { state, timetable } = open(request);
  const lessons = lessonsOn(timetable, [on]);
  const teachers = new Map([...itemsOf(timetable).values()].map((t) => [t.staffId, t.staffName]));
  const items: CoverBlock[] = lessons.map((l) => {
    const saved = state.cover.get(coverKey(l));
    const { teachingId, groupId, staffId, firstHour, lastHour } = l;
    const block: CoverSlot = { teachingId, staffId, day: on, firstHour, lastHour };
    if (groupId) block.groupId = groupId;
    const result: CoverBlock = {
      slot: block,
      status: saved?.status ?? "regular",
      version: saved?.version ?? 0,
      task: saved?.task ?? "",
      written: state.journal.has(coverKey(l)),
      canUndo: canUndo(state, saved),

      free: [...teachers].flatMap(([id, name]) =>
        name &&
        !lessons.some(
          (other) =>
            other.firstHour <= lastHour &&
            other.lastHour >= firstHour &&
            (other.staffId === id ||
              (other !== l && state.cover.get(coverKey(other))?.replacement === id)),
        )
          ? [{ id, name }]
          : [],
      ),
    };
    if (saved?.replacement) result.replacement = saved.replacement;
    return result;
  });
  return { items };
}

export function demoWeek(request: Request) {
  const { state, timetable } = open(request);
  const from = new URL(request.url).searchParams.get("from") ?? today();
  const days = Array.from({ length: 5 }, (_, i) => addDays(from, i));
  const items = lessonsOn(timetable, days).filter(
    (l) => state.cover.get(coverKey(l))?.status !== "vacant",
  );
  for (const [i, item] of items.entries()) {
    const key = [item.teachingId, item.day, item.firstHour, item.groupId].join("/");
    const cover = state.cover.get(key);
    if (cover?.replacement) {
      item.staffId = cover.replacement;
      item.task = cover.task;
      const name = [...itemsOf(timetable).values()].find(
        (t) => t.staffId === cover.replacement,
      )?.staffName;
      if (name) item.staffName = name;
    }
    const written = state.journal.get(key);
    if (written) item.entry = written;
    else if (item.day < today() && i % 4)
      item.entry = {
        lastHour: item.lastHour,
        outcome: "taught",
        topic: "Latihan soal dan pembahasan",
        note: "",
        version: 1,
      };
  }
  return {
    items: items.toSorted((a, b) => a.day.localeCompare(b.day) || a.firstHour - b.firstHour),
    schoolDays: days,
    calendarConfirmed: true,
    scope: "all",
    staffId: timetable.staffId,
    today: today(),
    writeFrom: addDays(today(), -14),
  };
}

function roster(state: State, classGroupId: string): PupilGroups {
  return (
    state.groups.get(classGroupId) ?? {
      classGroupId,
      version: 0,
      divisions: [],
      pupils: demoClassPupils()
        .filter((p) => p.classGroupId === classGroupId)
        .map(({ studentId, name }) => ({ id: studentId, name })),
    }
  );
}

function loadOf(timetable: Timetable) {
  const teachers = new Map<string, TeacherLoad>();
  const items = itemsOf(timetable);
  for (const row of timetable.classes) {
    for (const lesson of row.lessons) {
      const item = items.get(keyOf(lesson));
      const hour = timetable.hours.days
        .find((d) => d.weekday === lesson.weekday)
        ?.hours.find((h) => h.number === lesson.hour);
      if (!item || !hour) continue;
      const { staffId, staffName, subjectName, group } = item;
      const teacher: TeacherLoad = teachers.get(staffId) ?? {
        staffId,
        ...(staffName ? { staffName } : {}),
        lessons: 0,
        minutes: 0,
        parts: [],
      };
      const minutes = toMinutes(hour.endsAt) - toMinutes(hour.startsAt);
      teacher.lessons++;
      teacher.minutes += minutes;
      const part = teacher.parts.find(
        (p) =>
          p.classGroupName === row.classGroupName &&
          p.subjectName === subjectName &&
          p.groupName === group?.name,
      );
      if (part) {
        part.lessons++;
        part.minutes += minutes;
      } else
        teacher.parts.push({
          classGroupName: row.classGroupName,
          subjectName,
          ...(group ? { groupName: group.name } : {}),
          lessons: 1,
          minutes,
        });
      teachers.set(staffId, teacher);
    }
  }
  return [...teachers.values()].toSorted((a, b) => b.lessons - a.lessons);
}

export const demoTimetableHandlers = [
  http.get(`${base}/classes/:id/groups`, ({ request, params }) =>
    HttpResponse.json(roster(open(request).state, String(params.id))),
  ),
  http.put(`${base}/classes/:id/groups`, async ({ request, params }) => {
    const { state, timetable } = open(request);
    const current = roster(state, String(params.id));
    const form = (await request.json()) as PupilGroupsForm;
    const divisions = form.divisions.map((division) => {
      const assigned = new Set(division.groups.flatMap((g) => g.studentIds));
      return {
        id: division.id ?? crypto.randomUUID(),
        name: division.name,
        withoutStudentIds: current.pupils.map((p) => p.id).filter((id) => !assigned.has(id)),
        groups: division.groups.map((g) => {
          const name = timetable.teaching.find((t) => t.staffId === g.staffId)?.staffName;
          return { ...g, id: g.id ?? crypto.randomUUID(), ...(name ? { staffName: name } : {}) };
        }),
      };
    });
    const saved = { ...current, version: current.version + 1, divisions };
    const ids = new Set(divisions.flatMap((d) => d.groups.map((g) => g.id)));
    const plan = state.lessons.get(current.classGroupId);
    if (plan) plan.items = plan.items.filter((l) => !l.groupId || ids.has(l.groupId));
    state.groups.set(current.classGroupId, saved);
    return HttpResponse.json(saved);
  }),
  http.get(`${base}/timetables/:year/cover/:day`, ({ request, params }) =>
    HttpResponse.json(demoCover(request, String(params.day))),
  ),
  http.put(`${base}/timetables/:year/cover/:day`, async ({ request, params }) => {
    const { state } = open(request);
    const change = (await request.json()) as CoverForm;
    const key = coverKey(change.slot);
    const version = (state.cover.get(key)?.version ?? 0) + 1;
    const previous = state.cover.get(key);
    if (previous?.status === "swap" && previous.partner) {
      if (canUndo(state, previous)) {
        if (change.status !== "regular")
          return refusal("validation-failed", "Batalkan pertukaran terlebih dahulu");
        const other = coverKey(previous.partner);
        state.cover.set(other, {
          slot: previous.partner,
          status: "regular",
          task: "",
          version: (state.cover.get(other)?.version ?? 0) + 1,
        });
      } else if (
        !editable(state, change.slot) ||
        !["vacant", "substitute"].includes(change.status)
      ) {
        return refusal("validation-failed", "Pertukaran tidak bisa dibatalkan");
      }
    }
    if (change.partner) {
      const partner = change.partner;
      state.cover.set(coverKey(partner), {
        slot: partner,
        partner: change.slot,
        status: "swap",
        replacement: change.slot.staffId,
        task: "",
        version: (state.cover.get(coverKey(partner))?.version ?? 0) + 1,
      });
      change.replacement = partner.staffId;
    }
    state.cover.set(key, { ...change, version });
    return HttpResponse.json(demoCover(request, String(params.day)));
  }),
  http.get(`${base}/timetables/:year/load`, ({ request }) => {
    const on = new URL(request.url).searchParams.get("on") ?? today();
    return HttpResponse.json({
      day: on,
      known: on >= today(),
      items: on < today() ? [] : loadOf(open(request).timetable),
    });
  }),
  http.get(`${base}/family/timetable`, ({ request }) => {
    const { timetable, state } = open(request);
    const row = timetable.classes[0];
    if (!row) return HttpResponse.json({ days: [] });
    const groups = roster(state, row.classGroupId);
    const pupil = groups.pupils[0]?.id ?? "";
    const own = new Set(
      groups.divisions.flatMap((d) =>
        d.groups.filter((g) => g.studentIds.includes(pupil)).map((g) => g.id),
      ),
    );
    const items = itemsOf(timetable);
    const days = timetable.hours.days
      .map(({ weekday, hours }) => ({
        weekday,
        lessons: row.lessons.flatMap((lesson) => {
          if (lesson.weekday !== weekday || (lesson.groupId && !own.has(lesson.groupId))) return [];
          const item = items.get(keyOf(lesson));
          const change = [...state.cover.values()].find(
            (c) =>
              c.slot.day === addDays(mondayOf(today()), weekday - 1) &&
              keyOf(c.slot) === keyOf(lesson) &&
              c.slot.firstHour <= lesson.hour &&
              c.slot.lastHour >= lesson.hour,
          );
          const hour = hours.find((h) => h.number === lesson.hour);
          return item && hour
            ? [
                {
                  hour: lesson.hour,
                  room: lesson.room,
                  change: change?.status === "regular" ? undefined : change?.status,
                  startsAt: hour.startsAt,
                  endsAt: hour.endsAt,
                  subjectName: item.subjectName,
                  ...(item.group ? { groupName: item.group.name } : {}),
                },
              ]
            : [];
        }),
      }))
      .filter((d) => d.lessons.length);
    return HttpResponse.json({ days });
  }),
  http.get(`${base}/timetables/:year`, ({ request }) => HttpResponse.json(open(request).timetable)),
  http.put(`${base}/timetables/:year/hours`, async ({ request }) => {
    const { state } = open(request);
    const { days } = (await request.json()) as LessonHoursForm;
    state.hours = {
      version: state.hours.version + 1,
      days: days.map(({ weekday, hours }) => {
        let number = 0;
        return {
          weekday,
          hours: hours.map((h) => (h.label ? h : { ...h, number: (number += 1) })),
        };
      }),
    };
    return HttpResponse.json(state.hours);
  }),
  http.put(`${base}/classes/:id/timetable`, async ({ request, params }) => {
    const { state, timetable } = open(request);
    const { lessons } = (await request.json()) as TimetableForm;
    const row = timetable.classes.find(({ classGroupId }) => classGroupId === params.id);
    if (!row) return new HttpResponse(null, { status: 404 });
    const items = itemsOf(timetable);
    const rooms = new Set(
      timetable.classes
        .filter((c) => c !== row)
        .flatMap((c) =>
          c.lessons
            .filter((l) => l.room)
            .map((l) => slot(l.weekday, l.hour) + "/" + l.room?.trim().toLowerCase()),
        ),
    );
    const taken = new Set<string>();
    for (const lesson of lessons) {
      const staffId = items.get(keyOf(lesson))?.staffId ?? "";
      const at = slot(lesson.weekday, lesson.hour);
      const room = lesson.room?.trim().toLowerCase();
      if (room) {
        if (rooms.has(at + "/" + room))
          return refusal("validation-failed", "Ruangan sudah dipakai pada jam tersebut");
        rooms.add(at + "/" + room);
      }
      if (taken.has(staffId + at) || elsewhere(timetable, staffId, row.classGroupId).has(at))
        return refusal("teacher-clash", "Seorang guru dijadwalkan di dua kelas pada jam yang sama");
      taken.add(staffId + at);
    }
    const saved = { version: row.version + 1, items: lessons };
    state.lessons.set(row.classGroupId, saved);
    return HttpResponse.json({ ...row, version: saved.version, lessons });
  }),
  http.get(`${base}/journal`, ({ request }) => HttpResponse.json(demoWeek(request))),
  http.put(`${base}/journal/:teaching/:day/:hour`, async ({ request, params }) => {
    const { state } = open(request);
    const key = [
      params.teaching,
      params.day,
      params.hour,
      new URL(request.url).searchParams.get("groupId"),
    ].join("/");
    const form = (await request.json()) as JournalForm;
    const saved = { ...form, version: (state.journal.get(key)?.version ?? 0) + 1 };
    state.journal.set(key, saved);
    return HttpResponse.json(saved);
  }),
];

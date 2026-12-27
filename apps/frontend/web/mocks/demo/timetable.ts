import type {
  ClassTeaching,
  JournalForm,
  JournalLesson,
  LessonHoursForm,
  LessonPost,
  Timetable,
  TimetableForm,
} from "@cendekia/api-client/academic";
import { http, HttpResponse } from "msw";

import { toMinutes, toTime } from "~/features/timetable/model/hours";
import { addDays } from "~/features/timetable/model/journal";
import { elsewhere, slot } from "~/features/timetable/model/schedule";

import { demoTeaching } from "./grading";

// A synthetic week for mock mode. The server keeps the real rules; this only repeats the ones a screen shows.
type Written = JournalForm & { version: number };
type State = {
  hours: Timetable["hours"];
  lessons: Map<string, { version: number; items: LessonPost[] }>;
  journal: Map<string, Written>;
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
    journal: new Map(),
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
  const subjects = new Map(timetable.teaching.map((t) => [t.id, t]));
  const items: JournalLesson[] = [];
  for (const [i, on] of days.entries())
    for (const row of timetable.classes)
      for (const { weekday, hour, teachingId } of row.lessons) {
        const subject = subjects.get(teachingId);
        const last = items.at(-1);
        if (weekday !== i + 1 || !subject) continue;
        if (last?.day === on && last.teachingId === teachingId && last.lastHour === hour - 1) {
          last.lastHour = hour;
          continue;
        }
        items.push({
          day: on,
          firstHour: hour,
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

function week(request: Request) {
  const { state, timetable } = open(request);
  const from = new URL(request.url).searchParams.get("from") ?? today();
  const days = Array.from({ length: 5 }, (_, i) => addDays(from, i));
  const items = lessonsOn(timetable, days);
  for (const [i, item] of items.entries()) {
    const key = [item.teachingId, item.day, item.firstHour].join("/");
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

export const demoTimetableHandlers = [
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
    for (const { teachingId, weekday, hour } of lessons) {
      const staffId = timetable.teaching.find(({ id }) => id === teachingId)?.staffId ?? "";
      if (elsewhere(timetable, staffId, row.classGroupId).has(slot(weekday, hour)))
        return refusal("teacher-clash", "Seorang guru dijadwalkan di dua kelas pada jam yang sama");
    }
    const saved = { version: row.version + 1, items: lessons };
    state.lessons.set(row.classGroupId, saved);
    return HttpResponse.json({ ...row, version: saved.version, lessons });
  }),
  http.get(`${base}/journal`, ({ request }) => HttpResponse.json(week(request))),
  http.put(`${base}/journal/:teaching/:day/:hour`, async ({ request, params }) => {
    const { state } = open(request);
    const key = [params.teaching, params.day, params.hour].join("/");
    const form = (await request.json()) as JournalForm;
    const saved = { ...form, version: (state.journal.get(key)?.version ?? 0) + 1 };
    state.journal.set(key, saved);
    return HttpResponse.json(saved);
  }),
];

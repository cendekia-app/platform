import type { JournalLesson, JournalWeek } from "@cendekia/api-client/academic";
import type { PlannedMeeting } from "@cendekia/api-client/learning";

import type { Lesson } from "~/api/lessons";
import { isSchoolDay } from "~/lib/week";

/** One subject of a class on one day, with the plan it follows. */
export type Meeting = Pick<JournalLesson, "day" | "teachingId" | "staffId" | "staffName"> & {
  className: string;
  subjectId: string;
  subjectName: string;
  /** The first and last lesson hour; absent when the timetable no longer has this lesson. */
  hours?: [first: number, last: number];
  plan?: PlannedMeeting;
};

const at = ({ teachingId, day }: Pick<Meeting, "teachingId" | "day">) => `${teachingId} ${day}`;

/**
 * The lessons of the timetable on open days with their plans, by day. A plan whose lesson left the timetable stays in
 * sight, so that the teacher can take it to another day.
 */
export function meetingsOf(
  week: JournalWeek,
  plans: readonly PlannedMeeting[],
  lessons: readonly Lesson[],
): Meeting[] {
  const planAt = new Map(plans.map((plan) => [at(plan), plan]));
  const lessonOf = new Map(lessons.map((lesson) => [lesson.id, lesson]));
  const place = (teachingId: string) => {
    const lesson = lessonOf.get(teachingId);
    return {
      staffId: lesson?.staffId ?? "",
      className: lesson?.className ?? "",
      subjectId: lesson?.subjectId ?? "",
      subjectName: lesson?.subjectName ?? "",
    };
  };
  // Groups of one subject share its plan: one meeting for the hour, the subject teacher's own when they take a group.
  const hours = new Map<string, JournalLesson>();
  for (const item of week.items) {
    if (!item.planned || !isSchoolDay(week, item.day)) continue;
    const key = `${at(item)} ${item.firstHour}`;
    if (!hours.has(key) || item.staffId === place(item.teachingId).staffId) hours.set(key, item);
  }
  const timetable = [...hours.values()].map((item): Meeting => {
    const plan = planAt.get(at(item));
    const meeting: Meeting = {
      day: item.day,
      teachingId: item.teachingId,
      subjectId: place(item.teachingId).subjectId,
      staffId: item.staffId,
      className: item.classGroupName,
      subjectName: item.subjectName,
      hours: [item.firstHour, item.lastHour],
    };
    if (item.staffName) meeting.staffName = item.staffName;
    if (plan) meeting.plan = plan;
    return meeting;
  });
  const taught = new Set(timetable.map(at));
  const loose = plans
    .filter((plan) => !taught.has(at(plan)))
    .map((plan): Meeting =>
      Object.assign(place(plan.teachingId), { day: plan.day, teachingId: plan.teachingId, plan }),
    );
  return [...timetable, ...loose].toSorted(
    (a, b) => a.day.localeCompare(b.day) || (a.hours?.[0] ?? 99) - (b.hours?.[0] ?? 99),
  );
}

export function byDay(meetings: readonly Meeting[]) {
  return [...Map.groupBy(meetings, ({ day }) => day)].map(([day, items]) => ({ day, items }));
}

export type TeacherPlans = { staffId: string; name?: string; lessons: number; planned: number };

/** How many lessons of each teacher have a plan this week, those with the most left first. */
export function perTeacher(meetings: readonly Meeting[]): TeacherPlans[] {
  const rows = new Map<string, TeacherPlans>();
  for (const { staffId, staffName, hours, plan } of meetings) {
    if (!hours) continue;
    const name = staffName ? { name: staffName } : {};
    const row = rows.get(staffId) ?? { staffId, ...name, lessons: 0, planned: 0 };
    row.lessons += 1;
    if (plan) row.planned += 1;
    rows.set(staffId, row);
  }
  const left = ({ lessons, planned }: TeacherPlans) => lessons - planned;
  return [...rows.values()].toSorted(
    (a, b) => left(b) - left(a) || (a.name ?? "").localeCompare(b.name ?? "", "id"),
  );
}

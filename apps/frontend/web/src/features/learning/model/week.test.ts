import type { JournalLesson, JournalWeek } from "@cendekia/api-client/academic";
import { describe, expect, it } from "vitest";

import type { Lesson } from "~/api/lessons";

import { byDay, meetingsOf, perTeacher } from "./week";

const monday = "2027-01-11";
const tuesday = "2027-01-12";
const lesson = (id: string, staffId: string, className: string): Lesson => ({
  id,
  staffId,
  subjectId: "maths",
  subjectName: "Matematika",
  grade: "Kelas 4",
  className,
});
const lessons = [lesson("t4a", "tari", "4A"), lesson("t4b", "dedi", "4B")];
const taught = (teachingId: string, day: string, firstHour: number, planned = true) => {
  const { staffId, className, subjectName } =
    lessons.find(({ id }) => id === teachingId) ?? lesson("", "", "");
  const row: JournalLesson = {
    teachingId,
    day,
    firstHour,
    lastHour: firstHour + 1,
    planned,
    staffId,
    staffName: staffId,
    subjectName,
    classGroupId: className,
    classGroupName: className,
  };
  return row;
};
const week = (items: JournalLesson[], schoolDays = [monday, tuesday]): JournalWeek => ({
  items,
  schoolDays,
  calendarConfirmed: true,
  scope: "all",
  today: monday,
  writeFrom: monday,
});
const plan = (teachingId: string, day: string) => ({
  teachingId,
  day,
  planId: "p1",
  planTitle: "Pecahan",
  complete: true,
});

describe("the lessons of a week with their plans", () => {
  it("lists them by day and hour, each with its own plan", () => {
    const meetings = meetingsOf(
      week([taught("t4b", tuesday, 1), taught("t4a", monday, 3), taught("t4b", monday, 1)]),
      [plan("t4a", monday)],
      lessons,
    );
    expect(meetings.map(({ className, day, plan: has }) => [className, day, !!has])).toEqual([
      ["4B", monday, false],
      ["4A", monday, true],
      ["4B", tuesday, false],
    ]);
    expect(byDay(meetings).map(({ items }) => items.length)).toEqual([2, 1]);
  });

  it("leaves out closed days and journals outside the timetable", () => {
    const items = [taught("t4a", tuesday, 1), taught("t4a", monday, 1, false)];
    expect(meetingsOf(week(items, [monday]), [], lessons)).toEqual([]);
  });

  it("shares a plan between groups and ignores a former group's journal at the same hour", () => {
    const hour = taught("t4a", monday, 1);
    const first = { ...hour, groupId: "morning", staffId: "dedi", staffName: "dedi" };
    const second = { ...hour, groupId: "afternoon" };
    const removed = { ...hour, groupId: "former", planned: false };
    const meetings = meetingsOf(week([first, second, removed]), [plan("t4a", monday)], lessons);
    expect(meetings).toHaveLength(1);
    expect(meetings[0]).toMatchObject({ staffId: "tari", hours: [1, 2], plan: { planId: "p1" } });
  });

  it("keeps a plan in sight when its lesson left the timetable", () => {
    const [left] = meetingsOf(week([]), [plan("t4a", monday)], lessons);
    expect(left).toMatchObject({ className: "4A", subjectId: "maths", staffId: "tari" });
    expect(left?.hours).toBeUndefined();
  });

  it("puts the teacher with the most unplanned lessons first", () => {
    const items = [
      taught("t4a", monday, 1),
      taught("t4a", tuesday, 1),
      taught("t4b", monday, 1),
      taught("t4b", tuesday, 1),
    ];
    const plans = [plan("t4a", monday), plan("t4a", tuesday), plan("t4b", monday)];
    expect(perTeacher(meetingsOf(week(items), plans, lessons))).toEqual([
      { staffId: "dedi", name: "dedi", lessons: 2, planned: 1 },
      { staffId: "tari", name: "tari", lessons: 2, planned: 2 },
    ]);
  });
});

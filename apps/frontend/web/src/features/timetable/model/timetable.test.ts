import type { JournalLesson, JournalWeek, Timetable } from "@cendekia/api-client/academic";
import { describe, expect, it } from "vitest";

import { daySpan, joinWeek, mondayOf, weekParts } from "~/lib/week";

import { dayGroups, daysName, part, planFits, planOf, timed, withPlan } from "./hours";
import { byDay, canWriteOn, missing, ownWeek, perTeacher } from "./journal";
import {
  assignRooms,
  classSheet,
  teacherSheet,
  cellsOf,
  elsewhere,
  gridRows,
  lessonsOf,
  placed,
  sameCells,
} from "./schedule";

const monday = {
  weekday: 1,
  hours: [
    { number: 1, startsAt: "07:00", endsAt: "07:40" },
    { label: "Istirahat", startsAt: "07:40", endsAt: "07:55" },
    { number: 2, startsAt: "07:55", endsAt: "08:35" },
  ],
};
const friday = { weekday: 5, hours: [{ number: 1, startsAt: "07:30", endsAt: "08:00" }] };
const week = { version: 3, days: [monday, { ...monday, weekday: 2 }, friday] };

describe("lesson hours", () => {
  it("turns a saved day into lengths and back", () => {
    const plan = planOf(monday);
    expect(plan.parts.map(({ minutes, label }) => [minutes, label])).toEqual([
      [40, undefined],
      [15, "Istirahat"],
      [40, undefined],
    ]);
    expect(timed(plan).at(-1)).toMatchObject({ number: 2, startsAt: "07:55", endsAt: "08:35" });
  });

  it("moves the later times when one part grows, and fills an unnamed gap with a break", () => {
    const plan = planOf(monday);
    expect(timed({ ...plan, parts: [part(60), ...plan.parts.slice(1)] })[2]?.startsAt).toBe(
      "08:15",
    );
    const gap = { weekday: 1, hours: [monday.hours[0], monday.hours[2]].flatMap((h) => h ?? []) };
    expect(planOf(gap).parts[1]).toMatchObject({ minutes: 15, label: "Istirahat" });
  });

  it("refuses a nameless break, a lesson without length and a day past midnight", () => {
    expect(planFits({ start: "07:00", parts: [part(40)] })).toBe(true);
    expect(planFits({ start: "07:00", parts: [part(15, " ")] })).toBe(false);
    expect(planFits({ start: "07:00", parts: [part(0)] })).toBe(false);
    expect(planFits({ start: "23:00", parts: [part(60)] })).toBe(false);
  });

  it("groups equal days and replaces only the chosen ones", () => {
    expect(dayGroups(week).map(({ weekdays }) => weekdays)).toEqual([[1, 2], [5]]);
    expect(daysName([1, 2, 3])).toBe("Senin–Rabu");
    expect(daysName([1, 3])).toBe("Senin, Rabu");
    const next = withPlan(week, [1, 2], [1, 3], { start: "07:00", parts: [part(40)] });
    expect(next.map(({ weekday, hours }) => [weekday, hours.length])).toEqual([
      [1, 1],
      [3, 1],
      [5, 1],
    ]);
  });
});

const taught = (id: string, staffId: string, classGroupId: string) => ({
  id,
  staffId,
  classGroupId,
  subjectId: "s",
  subjectName: "Matematika",
});
const row = (id: string, lessons: Timetable["classes"][number]["lessons"]) => ({
  classGroupId: id,
  classGroupName: id.toUpperCase(),
  gradeLevelName: "Kelas 4",
  version: 1,
  lessons,
});
const timetable: Timetable = {
  hours: week,
  groups: [],
  teaching: [taught("t1", "ana", "a"), taught("t2", "ana", "b"), taught("t3", "budi", "b")],
  classes: [
    row("a", []),
    row("b", [
      { weekday: 1, hour: 1, teachingId: "t2" },
      { weekday: 1, hour: 2, teachingId: "t3" },
    ]),
  ],
};

describe("a class's week", () => {
  it("places, replaces and clears an hour", () => {
    const one = placed({}, "1-1", "t1");
    expect(lessonsOf(one)).toEqual([{ weekday: 1, hour: 1, teachingId: "t1" }]);
    expect(placed(one, "1-1", "t9")).toEqual({ "1-1": "t9" });
    expect(placed(one, "1-1", "t1")).toEqual({});
    expect(sameCells(one, cellsOf(lessonsOf(one)))).toBe(true);
    expect(sameCells(one, { "1-1": "t9" })).toBe(false);
  });

  it("keeps unchanged rooms and respects explicit clearing", () => {
    const lesson = { weekday: 1, hour: 1, teachingId: "t1" };
    const saved = row("a", [{ ...lesson, room: "Lab" }]);
    expect(assignRooms([lesson], saved, {})).toEqual(saved.lessons);
    expect(assignRooms([lesson], saved, { "1-1-t1": "" })).toEqual([{ ...lesson, room: "" }]);
    expect(lesson).not.toHaveProperty("room");
  });

  it("keeps simultaneous groups separate and drops rooms of removed lessons", () => {
    const a = { weekday: 1, hour: 1, teachingId: "t1", groupId: "a" };
    const b = { ...a, groupId: "b" };
    const saved = row("a", [
      { ...a, room: "Lab" },
      { ...b, room: "Aula" },
    ]);
    expect(assignRooms([b, a], saved, { "1-1-b": "Kelas" })).toEqual([
      { ...b, room: "Kelas" },
      { ...a, room: "Lab" },
    ]);
    const fresh = { ...a, groupId: "c" };
    expect(assignRooms([fresh], saved, {})).toEqual([{ ...fresh, room: "" }]);
  });

  it("prints the room only in its booked hour for both views", () => {
    const group = row("b", [
      { weekday: 1, hour: 1, teachingId: "t2", room: "Lab" },
      { weekday: 1, hour: 2, teachingId: "t2" },
    ]);
    const table = { ...timetable, classes: [group] };
    for (const sheet of [classSheet(table, group), teacherSheet(table, { id: "ana" })]) {
      expect(sheet.tiles.get("1-1")?.[0]?.sub).toContain("Lab");
      expect(sheet.tiles.get("1-2")?.[0]?.sub).not.toContain("Lab");
    }
  });
  it("knows where a teacher already is", () => {
    expect([...elsewhere(timetable, "ana", "a").keys()]).toEqual(["1-1"]);
    expect(elsewhere(timetable, "ana", "b").size).toBe(0);
  });

  it("shows the time most days share", () => {
    expect(gridRows(timetable)).toEqual([
      { number: 1, startsAt: "07:00", endsAt: "07:40" },
      { number: 2, startsAt: "07:55", endsAt: "08:35" },
    ]);
  });
});

const lesson = (day: string, staffId: string, written = false): JournalLesson => ({
  day,
  firstHour: 1,
  lastHour: 1,
  teachingId: `t-${staffId}`,
  classGroupId: "a",
  classGroupName: "4A",
  subjectName: "Matematika",
  staffId,
  staffName: staffId,
  planned: true,
  ...(written
    ? { entry: { lastHour: 1, outcome: "taught", topic: "Pecahan", note: "", version: 1 } }
    : {}),
});

describe("journals", () => {
  const items = [
    lesson("2027-02-08", "ana", true),
    lesson("2027-02-09", "ana"),
    lesson("2027-02-10", "budi"),
    lesson("2027-02-12", "budi"),
    lesson("2027-02-13", "budi"),
  ];
  const journal: JournalWeek = {
    items,
    schoolDays: ["2027-02-08", "2027-02-09", "2027-02-11", "2027-02-12", "2027-02-13"],
    calendarConfirmed: true,
    scope: "all",
    staffId: "budi",
    today: "2027-02-12",
    writeFrom: "2027-01-29",
  };

  it("asks only for lessons that took place on a school day", () => {
    expect(items.map((item) => missing(item, journal))).toEqual([false, true, false, true, false]);
    expect(missing(lesson("2027-02-10", "budi"), { ...journal, calendarConfirmed: false })).toBe(
      true,
    );
    expect(byDay(items, journal).map(({ on }) => on)).not.toContain("2027-02-10");
  });

  it("counts per teacher and lets people write their own past lessons", () => {
    expect(perTeacher(journal)).toMatchObject([
      { staffId: "ana", due: 2, written: 1, missing: 1 },
      { staffId: "budi", due: 1, written: 0, missing: 1 },
    ]);
    expect(items.map((item) => canWriteOn(item, journal))).toEqual([
      false,
      false,
      true,
      true,
      false,
    ]);
  });

  it("joins a week that crosses two school years, and leaves out the days between them", () => {
    const old = { id: "old", startsOn: "2026-07-13", endsOn: "2027-02-09" };
    const next = { id: "next", startsOn: "2027-02-11", endsOn: "2027-12-18" };
    const parts = [
      { schoolYearId: "old", from: "2027-02-08", to: "2027-02-09" },
      { schoolYearId: "next", from: "2027-02-11", to: "2027-02-14" },
    ];
    expect(weekParts([next, old], "2027-02-08", "2027-02-14")).toEqual(parts);
    expect(weekParts([old, next], "2027-02-08", "2027-02-14")).toEqual(parts);
    expect(weekParts([old, next], "2027-02-10", "2027-02-10")).toEqual([]);

    const wednesday = lesson("2027-02-10", "budi");
    const joined = joinWeek(
      [
        { ...journal, items: [wednesday], calendarConfirmed: false, schoolDays: [] },
        { ...journal, items: [lesson("2027-02-12", "budi")], schoolDays: ["2027-02-11"] },
      ],
      "2027-02-12",
    );
    // The first part has no confirmed calendar, the second closed its Friday.
    expect(joined.items.map((item) => missing(item, joined))).toEqual([true, false]);
    expect(joined).toMatchObject({ scope: "all", staffId: "budi" });
    expect(joinWeek([], "2027-02-12").items).toEqual([]);
  });

  it("shows a teacher their own lessons of today and nothing to who does not teach", () => {
    expect(ownWeek(journal)).toEqual({ lessons: [items[3]], left: 1 });
    expect(ownWeek({ ...journal, today: "2027-02-11" })).toEqual({ lessons: [], left: 0 });
    expect(ownWeek({ ...journal, staffId: "cici" })).toBeUndefined();
    expect(ownWeek({ ...journal, staffId: undefined })).toBeUndefined();
  });

  it("finds the week of a day", () => {
    expect(mondayOf("2027-02-14")).toBe("2027-02-08");
    expect(mondayOf("2027-02-08")).toBe("2027-02-08");
    expect(daySpan("2027-02-08", "2027-02-14")).toBe("8–14 Feb 2027");
  });
});

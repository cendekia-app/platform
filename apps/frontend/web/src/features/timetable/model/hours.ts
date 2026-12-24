import type { LessonHours, SchoolDay, SchoolDayForm } from "@cendekia/api-client/academic";
import { m } from "@cendekia/i18n/messages";

/** One part of a school day: a lesson, or a break with a name. */
export type Part = { key: string; label?: string; minutes: number };
export type DayPlan = { start: string; parts: Part[] };

const names = [
  m.policy_day_1,
  m.policy_day_2,
  m.policy_day_3,
  m.policy_day_4,
  m.policy_day_5,
  m.policy_day_6,
  m.policy_day_7,
];
export const weekdays = [1, 2, 3, 4, 5, 6, 7] as const;
export const dayName = (weekday: number) => names[weekday - 1]?.() ?? "";

export const toMinutes = (time: string) => {
  const [hour = 0, minute = 0] = time.split(":").map(Number);
  return hour * 60 + minute;
};
export const toTime = (minutes: number) =>
  `${String(Math.floor(minutes / 60)).padStart(2, "0")}:${String(minutes % 60).padStart(2, "0")}`;

/** "07:00" as people write it here. */
export const shown = (time: string) => time.replace(":", ".");

let made = 0;
export const part = (minutes: number, label?: string): Part => ({
  key: `part-${(made += 1)}`,
  minutes,
  ...(label === undefined ? {} : { label }),
});

/** A usual morning to start from: eight lessons with two breaks. */
export function usualDay(minutes = 40): DayPlan {
  const lesson = () => part(minutes);
  return {
    start: "07:00",
    parts: [
      lesson(),
      lesson(),
      lesson(),
      part(15, m.tt_break()),
      lesson(),
      lesson(),
      lesson(),
      part(30, m.tt_break_noon()),
      lesson(),
      lesson(),
    ],
  };
}

/** A saved day as parts with a length. Time that nothing fills becomes a break. */
export function planOf(day: SchoolDay): DayPlan {
  const start = day.hours[0]?.startsAt ?? "07:00";
  const parts: Part[] = [];
  let end = toMinutes(start);
  for (const hour of day.hours) {
    const from = toMinutes(hour.startsAt);
    if (from > end) parts.push(part(from - end, m.tt_break()));
    end = toMinutes(hour.endsAt);
    parts.push(part(end - from, hour.label));
  }
  return { start, parts };
}

/** The parts laid end to end from the start of the day; a lesson gets its number. */
export function timed({ start, parts }: DayPlan) {
  let at = toMinutes(start);
  let number = 0;
  return parts.map((row) => {
    const from = at;
    at += row.minutes;
    return {
      ...row,
      number: row.label === undefined ? (number += 1) : undefined,
      startsAt: toTime(from),
      endsAt: toTime(at),
    };
  });
}

/** Whether every part has a length and a name, and the day ends before midnight. */
export const planFits = (plan: DayPlan) =>
  plan.parts.length <= 24 &&
  plan.parts.every(
    ({ label, minutes }) => minutes >= 5 && (label === undefined || label.trim().length >= 2),
  ) &&
  plan.parts.reduce((sum, { minutes }) => sum + minutes, toMinutes(plan.start)) < 24 * 60;

const formOf = (weekday: number, plan: DayPlan): SchoolDayForm => ({
  weekday,
  hours: timed(plan).map(({ label, startsAt, endsAt }) => ({
    startsAt,
    endsAt,
    ...(label === undefined ? {} : { label: label.trim() }),
  })),
});

/** The whole week with `plan` on the chosen days; a day of the edited group that was unticked has no lessons. */
export function withPlan(
  week: LessonHours,
  edited: readonly number[],
  chosen: readonly number[],
  plan: DayPlan,
): SchoolDayForm[] {
  const kept = week.days
    .filter(({ weekday }) => !chosen.includes(weekday) && !edited.includes(weekday))
    .map(({ weekday, hours }) => ({
      weekday,
      hours: hours.map(({ startsAt, endsAt, label }) => ({
        startsAt,
        endsAt,
        ...(label === undefined ? {} : { label }),
      })),
    }));
  return [
    ...kept,
    ...(plan.parts.length ? chosen.map((weekday) => formOf(weekday, plan)) : []),
  ].toSorted((a, b) => a.weekday - b.weekday);
}

/** Days with the same hours belong together, so a week usually reads as two or three lists. */
export function dayGroups(week: LessonHours) {
  const groups = new Map<string, { weekdays: number[]; day: SchoolDay }>();
  for (const day of week.days) {
    const key = JSON.stringify(
      day.hours.map(({ startsAt, endsAt, label }) => [startsAt, endsAt, label]),
    );
    const group = groups.get(key);
    if (group) group.weekdays.push(day.weekday);
    else groups.set(key, { weekdays: [day.weekday], day });
  }
  return [...groups.values()];
}

/** "Senin–Kamis" for days in a row, "Senin, Rabu" otherwise. */
export function daysName(days: readonly number[]) {
  const first = days[0];
  const last = days.at(-1);
  if (first === undefined || last === undefined) return "";
  if (days.length > 2 && last - first === days.length - 1)
    return `${dayName(first)}–${dayName(last)}`;
  return days.map(dayName).join(", ");
}

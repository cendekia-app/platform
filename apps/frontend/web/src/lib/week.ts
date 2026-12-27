import type { JournalWeek } from "@cendekia/api-client/academic";
import { m } from "@cendekia/i18n/messages";

const day = 86_400_000;

export const addDays = (iso: string, count: number) =>
  new Date(Date.parse(`${iso}T00:00:00Z`) + count * day).toISOString().slice(0, 10);

const range = new Intl.DateTimeFormat("id-ID", {
  day: "numeric",
  month: "short",
  year: "numeric",
  timeZone: "UTC",
});
/** "8–14 Feb 2027", and "8 Feb 2027" for one day. */
export const daySpan = (from: string, to: string) =>
  range.formatRange(new Date(from), new Date(to));

/** The Monday of a day's week. */
export const mondayOf = (iso: string) =>
  addDays(iso, -((new Date(`${iso}T00:00:00Z`).getUTCDay() + 6) % 7));

export const validDay = (value: string | null): value is string =>
  !!value && /^\d{4}-\d{2}-\d{2}$/.test(value) && !Number.isNaN(Date.parse(`${value}T00:00:00Z`));

/** Whether the school was open that day; without a confirmed calendar every day counts. */
export const isSchoolDay = (
  { calendarConfirmed, schoolDays }: { calendarConfirmed: boolean; schoolDays: readonly string[] },
  on: string,
) => !calendarConfirmed || schoolDays.includes(on);

type Year = { id: string; startsOn: string; endsOn: string };
/** The part of a week inside each school year it touches, earliest first. */
export const weekParts = (years: readonly Year[], from: string, to: string) =>
  years
    .filter(({ startsOn, endsOn }) => startsOn <= to && endsOn >= from)
    .map(({ id, startsOn, endsOn }) => ({
      schoolYearId: id,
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
const names = [
  m.policy_day_1,
  m.policy_day_2,
  m.policy_day_3,
  m.policy_day_4,
  m.policy_day_5,
  m.policy_day_6,
  m.policy_day_7,
];
/** Monday is 1. */
export const weekdays = [1, 2, 3, 4, 5, 6, 7] as const;
export const dayName = (weekday: number) => names[weekday - 1]?.() ?? "";

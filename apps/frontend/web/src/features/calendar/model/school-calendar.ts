import type { SchoolEvent, SchoolYear } from "@cendekia/api-client/roster";
import type { Policy, PolicyChange, PolicyValue } from "@cendekia/api-client/setting";
import { formatHijriMonth } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { isDate, longDate, monthGrid, monthNames, parts, shift } from "@cendekia/ui/lib/calendar";

import { dateRanges } from "~/lib/day-ranges";
import type { HijriOf } from "~/lib/hijri";

/** What a line on the calendar is about. Only events are written here; the rest comes from where it is decided. */
export type EntryKind = SchoolEvent["kind"] | "holiday" | "term";

export type Entry = {
  key: string;
  kind: EntryKind;
  title: string;
  from: string;
  through: string;
  note: string;
  /** The event behind the line, when it can be changed on this page. */
  event?: SchoolEvent;
};

export const kindName: Record<EntryKind, () => string> = {
  activity: m.cal_kind_activity,
  exam: m.cal_kind_exam,
  meeting: m.cal_kind_meeting,
  holiday: m.cal_kind_holiday,
  term: m.cal_kind_term,
};

export const fromEvents = (events: readonly SchoolEvent[]): Entry[] =>
  events.map((event) => ({
    key: event.id,
    kind: event.kind,
    title: event.title,
    from: event.startsOn,
    through: event.endsOn,
    note: event.note,
    event,
  }));

type Changes = readonly Pick<PolicyChange, "effectiveFrom" | "previousValue" | "value">[];

/** Reads what a policy says on any day: the latest approved change that applies by then, or what held before the first. */
export function policyOn(policy: Pick<Policy, "value"> | undefined, changes: Changes) {
  const newest = changes.toSorted((a, b) => b.effectiveFrom.localeCompare(a.effectiveFrom));
  const before = newest.at(-1)?.previousValue ?? policy?.value;
  return (day: string): PolicyValue | undefined =>
    newest.find(({ effectiveFrom }) => effectiveFrom <= day)?.value ?? before;
}

/** The days off that hold on their own day, whichever change set them. */
export function holidaysOf(policy: Pick<Policy, "value"> | undefined, changes: Changes) {
  const on = policyOn(policy, changes);
  const named = [policy, ...changes].flatMap((source) => source?.value.dates ?? []);
  return [...new Set(named)].filter((day) => on(day)?.dates?.includes(day));
}

/** The days off of the attendance policy; neighbouring days read as one break. */
export const fromHolidays = (days: readonly string[]): Entry[] =>
  dateRanges(days).map(({ from, through }) => ({
    key: `holiday-${from}`,
    kind: "holiday",
    title: m.cal_holiday(),
    note: "",
    from,
    through,
  }));

/** The first and last day of each semester. */
export const fromYears = (years: readonly SchoolYear[]): Entry[] =>
  years.flatMap((year) =>
    year.semesters.flatMap(({ id, number, startsOn, endsOn }) =>
      [
        { day: startsOn, title: m.cal_term_starts({ number }) },
        { day: endsOn, title: m.cal_term_ends({ number }) },
      ].map(({ day, title }) => ({
        key: `term-${id}-${day}`,
        kind: "term" as const,
        title,
        from: day,
        through: day,
        note: m.cal_year({ year: year.name }),
      })),
    ),
  );

/** The entries that touch a span of days, earliest first; what ends sooner comes first on the same day. */
export const within = (entries: readonly Entry[], from: string, through: string) =>
  entries
    .filter((entry) => entry.from <= through && entry.through >= from)
    .toSorted(
      (a, b) =>
        a.from.localeCompare(b.from) ||
        a.through.localeCompare(b.through) ||
        a.title.localeCompare(b.title, "id"),
    );

/** A month written "YYYY-MM", as the address keeps it. */
export type Month = string;
export const isMonth = (text: string) => isDate(`${text}-01`);
export const monthOf = (day: string): Month => day.slice(0, 7);
export const moveMonth = (month: Month, by: number): Month =>
  monthOf(shift(`${month}-01`, { months: by }));

export function monthTitle(month: Month) {
  const { y, m: index } = parts(`${month}-01`);
  return `${monthNames()[index]} ${y}`;
}

export const monthSpan = (month: Month) => ({
  from: `${month}-01`,
  through: shift(`${moveMonth(month, 1)}-01`, { days: -1 }),
});

/** "Jumadil Akhir 1448 H dan Rajab 1448 H": the Hijri months a month touches, or nothing when none is shown. */
export function hijriMonths(month: Month, hijriOf: HijriOf) {
  const { from, through } = monthSpan(month);
  const names = [from, through].flatMap((day) => {
    const date = hijriOf(day);
    return date ? [formatHijriMonth(date)] : [];
  });
  return [...new Set(names)].join(m.cal_hijri_and());
}

/** The weeks that show a month, Monday first, without a last week that holds none of its days. */
export function weeksOf(month: Month) {
  const { y, m: index } = parts(`${month}-01`);
  const days = monthGrid(y, index);
  const weeks = Array.from({ length: 6 }, (_, week) => days.slice(week * 7, week * 7 + 7));
  return weeks.filter((week) => week.some((day) => day.inMonth));
}

/** "1 sampai 5 Desember 2026": month and year are said once when both ends share them. */
export function spanText({ from, through }: Pick<Entry, "from" | "through">) {
  if (from === through) return longDate(from);
  const [a, b] = [parts(from), parts(through)];
  const start =
    a.y !== b.y ? longDate(from) : a.m !== b.m ? `${a.d} ${monthNames()[a.m]}` : String(a.d);
  return m.cal_range({ from: start, through: longDate(through) });
}

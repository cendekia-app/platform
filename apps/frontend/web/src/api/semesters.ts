import type { SchoolYear } from "@cendekia/api-client/roster";
import { m } from "@cendekia/i18n/messages";

export type Semester = { id: string; name: string; startsOn: string; endsOn: string };

/** Newest first, with the one to open: the semester of today, else the last that began, else the first to come. */
export function semestersOf(years: readonly SchoolYear[], today: string) {
  const items: Semester[] = years
    .flatMap(({ name, semesters }) =>
      semesters.map(({ id, number, startsOn, endsOn }) => ({
        id,
        name: m.grd_semester_name({ number, year: name }),
        startsOn,
        endsOn,
      })),
    )
    .toSorted((a, b) => b.startsOn.localeCompare(a.startsOn));
  const current =
    items.find((s) => s.startsOn <= today && today <= s.endsOn) ??
    items.find((s) => s.startsOn <= today) ??
    items.at(-1);
  return { items, current: current?.id };
}

/** The day itself inside the semester, else its nearest end: during a holiday that is the last school day. */
export function dayWithin(semester: Semester | undefined, day: string) {
  if (!semester) return day;
  if (day < semester.startsOn) return semester.startsOn;
  return day > semester.endsOn ? semester.endsOn : day;
}

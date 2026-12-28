import type { SchoolYear, Semester } from "@cendekia/api-client/roster";

const DAYS = 31;

/** Semester 2 can take over the classes of semester 1 from a month before it starts until a month after. */
export function carryOverOpen(year: SchoolYear, term: Semester, today: string) {
  const since = (Date.parse(today) - Date.parse(term.startsOn)) / 86_400_000;
  return year.status === "active" && term.number === 2 && Math.abs(since) <= DAYS;
}

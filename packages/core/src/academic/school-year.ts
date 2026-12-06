/**
 * The Indonesian school year runs from July to June: semester 1 from July to December, semester 2 from January to
 * June. A school year is written "2026/2027".
 */

const FIRST_MONTH = 6; // July, as a Date month index

/** A school year, "2026/2027": the year it starts and the year it ends. */
export interface SchoolYear {
  start: number;
  end: number;
}

/** The school year a date falls in. */
export function schoolYearOf(date: Date): SchoolYear {
  const start = date.getMonth() >= FIRST_MONTH ? date.getFullYear() : date.getFullYear() - 1;
  return { start, end: start + 1 };
}

/** The semester a date falls in: 1 from July to December, 2 from January to June. */
export function semesterOf(date: Date): 1 | 2 {
  return date.getMonth() >= FIRST_MONTH ? 1 : 2;
}

/** Writes a school year the Indonesian way: "2026/2027". */
export function formatSchoolYear(y: SchoolYear): string {
  return `${y.start}/${y.end}`;
}

/** Reads "2026/2027"; null unless the second year follows the first. */
export function parseSchoolYear(s: string): SchoolYear | null {
  const m = /^(\d{4})\/(\d{4})$/.exec(s.trim());
  if (!m) return null;
  const start = Number(m[1]);
  const end = Number(m[2]);
  return end === start + 1 ? { start, end } : null;
}

/** First and last calendar day of a school year or one of its semesters, in local dates. */
export function schoolYearDates(y: SchoolYear, semester?: 1 | 2): { from: Date; to: Date } {
  if (semester === 1) return { from: new Date(y.start, 6, 1), to: new Date(y.start, 11, 31) };
  if (semester === 2) return { from: new Date(y.end, 0, 1), to: new Date(y.end, 5, 30) };
  return { from: new Date(y.start, 6, 1), to: new Date(y.end, 5, 30) };
}

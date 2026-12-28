import type { BookCalendar } from "@cendekia/api-client/accounting";
import { formatMonthYear } from "@cendekia/i18n";

/** A month is written as "2026-07". */
const iso = (year: number, month: number, day: number) =>
  new Date(Date.UTC(year, month, day)).toISOString().slice(0, 10);
const parts = (day: string) => [Number(day.slice(0, 4)), Number(day.slice(5, 7))] as const;

export const monthOf = (day: string) => day.slice(0, 7);
export const monthName = (month: string) =>
  formatMonthYear(new Date(`${month}-01T00:00:00Z`), { timeZone: "UTC" });

export const monthDays = (month: string) => {
  const [year, number] = parts(month);
  return { from: `${month}-01`, to: iso(year, number, 0) };
};

export const moveMonth = (month: string, count: number) => {
  const [year, number] = parts(month);
  return monthOf(iso(year, number - 1 + count, 1));
};

/** Every month from the first to the last, both included. */
export function monthsBetween(first: string, last: string): string[] {
  const months: string[] = [];
  for (let month = first; month <= last; month = moveMonth(month, 1)) months.push(month);
  return months;
}

type Start = Pick<BookCalendar, "firstMonth" | "since">;

/** The calendar year in which the year of the books around a day starts. */
export const bookYearOf = ({ firstMonth }: Start, day: string) => {
  const [year, month] = parts(day);
  return month < firstMonth ? year - 1 : year;
};

/** The months of a year of the books, without those before the books opened. */
export const monthsOfYear = ({ firstMonth, since }: Start, year: number) => {
  const first = monthOf(iso(year, firstMonth - 1, 1));
  return monthsBetween(first, moveMonth(first, 11)).filter((month) => month >= monthOf(since));
};

/** "2026/2027", or "2026" when the year follows the calendar. */
export const yearName = ({ firstMonth }: Start, year: number) =>
  firstMonth === 1 ? String(year) : `${year}/${year + 1}`;

/** Every year of the books up to a day, the latest first. */
export function bookYears(start: Start, day: string): number[] {
  const first = bookYearOf(start, start.since);
  const last = bookYearOf(start, day);
  return Array.from({ length: last - first + 1 }, (_, index) => last - index);
}

/** The month that closes next, once it has ended. */
export const monthToClose = ({ nextClose }: BookCalendar, today: string) =>
  nextClose < today ? nextClose : undefined;

export const isClosed = ({ closedThrough }: BookCalendar, day: string) =>
  !!closedThrough && day <= closedThrough;

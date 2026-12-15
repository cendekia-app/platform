/** Date helpers for the calendar, on ISO "YYYY-MM-DD" strings so no time zone ever shifts a day. */
const names = (options: Intl.DateTimeFormatOptions, at: (i: number) => Date, count: number) => {
  const format = new Intl.DateTimeFormat("id-ID", { ...options, timeZone: "UTC" });
  return Array.from({ length: count }, (_, i) => format.format(at(i)));
};
/** Indonesian month names, January first: "Januari". */
export const MONTHS = names({ month: "long" }, (i) => new Date(Date.UTC(2026, i, 1)), 12);
/** Short Indonesian weekday names, Monday first: "Sen". 5 January 2026 is a Monday. */
export const WEEKDAYS = names({ weekday: "short" }, (i) => new Date(Date.UTC(2026, 0, 5 + i)), 7);

const pad = (n: number) => String(n).padStart(2, "0");
const iso = (d: Date) => `${d.getUTCFullYear()}-${pad(d.getUTCMonth() + 1)}-${pad(d.getUTCDate())}`;

/** Year, zero-based month and day of an ISO date. */
export function parts(s: string) {
  const [y = 0, m = 1, d = 1] = s.split("-").map(Number);
  return { y, m: m - 1, d };
}

/** Six weeks of days for a month grid, Monday first, with the neighbouring months' days filling the edges. */
export function monthGrid(y: number, m: number): { date: string; inMonth: boolean }[] {
  const lead = (new Date(Date.UTC(y, m, 1)).getUTCDay() + 6) % 7;
  return Array.from({ length: 42 }, (_, i) => {
    const d = new Date(Date.UTC(y, m, 1 - lead + i));
    return { date: iso(d), inMonth: d.getUTCMonth() === m };
  });
}

/** Moves a date by days or months; a month move keeps the day when it exists, else the month's last day. */
export function shift(s: string, by: { days?: number; months?: number }): string {
  const { y, m, d } = parts(s);
  if (by.months) {
    const last = new Date(Date.UTC(y, m + by.months + 1, 0)).getUTCDate();
    return iso(new Date(Date.UTC(y, m + by.months, Math.min(d, last))));
  }
  return iso(new Date(Date.UTC(y, m, d + (by.days ?? 0))));
}

/** Monday 0 to Sunday 6. */
export const weekday = (s: string) => (new Date(`${s}T00:00:00Z`).getUTCDay() + 6) % 7;

/** "9 Desember 2026", the way every date field reads back its value. */
export function longDate(s: string): string {
  const { y, m, d } = parts(s);
  return `${d} ${MONTHS[m]} ${y}`;
}

import { dateTag } from "@cendekia/i18n";

/** Date helpers for the calendar, on ISO "YYYY-MM-DD" strings so no time zone ever shifts a day. */
const names = (options: Intl.DateTimeFormatOptions, at: (i: number) => Date, count: number) => {
  const made: Record<string, string[]> = {};
  return () => {
    const tag = dateTag();
    const format = () => new Intl.DateTimeFormat(tag, { ...options, timeZone: "UTC" });
    return (made[tag] ??= Array.from({ length: count }, (_, i) => format().format(at(i))));
  };
};
/** Month names, January first: "Januari". */
export const monthNames = names({ month: "long" }, (i) => new Date(Date.UTC(2026, i, 1)), 12);
/** Short weekday names, Monday first: "Sen". 5 January 2026 is a Monday. */
export const weekdayNames = names(
  { weekday: "short" },
  (i) => new Date(Date.UTC(2026, 0, 5 + i)),
  7,
);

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
  return `${d} ${monthNames()[m]} ${y}`;
}

/** True for a day that exists, written "YYYY-MM-DD". */
export function isDate(s: string): boolean {
  return /^\d{4}-\d{2}-\d{2}$/.test(s) && shift(s, {}) === s;
}

/**
 * What a person types into a date field, day first: digits gain their slashes ("0204" reads "02/04") and a full,
 * real date becomes ISO. Anything unfinished or impossible stays as typed, so a form can refuse it.
 */
export function typedDate(text: string): string {
  if (isDate(text)) return text;
  const pieces = text.split(/\D+/);
  const digits = pieces
    .map((piece, i) => (i < 2 && i < pieces.length - 1 && piece ? piece.padStart(2, "0") : piece))
    .join("")
    .slice(0, 8);
  const open = /\D$/.test(text);
  const slash = (at: number) => (digits.length > at || (open && digits.length === at) ? "/" : "");
  const written = `${digits.slice(0, 2)}${slash(2)}${digits.slice(2, 4)}${slash(4)}${digits.slice(4)}`;
  return toIso(written) ?? written;
}

/** "02/04/2016" as ISO, when that day exists. */
export function toIso(written: string): string | undefined {
  const date = written.replace(/^(\d{2})\/(\d{2})\/(\d{4})$/, "$3-$2-$1");
  return isDate(date) ? date : undefined;
}

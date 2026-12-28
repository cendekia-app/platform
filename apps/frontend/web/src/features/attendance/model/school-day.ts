import type { Class } from "@cendekia/api-client/attendance";
import { formatDate, formatMonthYear } from "@cendekia/i18n";

/** Noon keeps the calendar day in every Indonesian time zone. */
const noon = (day: string) => new Date(`${day}T12:00:00+07:00`);

/** "Senin, 11 Januari 2027". */
export const longDay = (day: string) => formatDate(noon(day), { weekday: true });
/** "Senin, 11 Jan 2027", for a line that shares its row with a status. */
export const shortDay = (day: string) => formatDate(noon(day), { weekday: true, month: "short" });
/** "11 Januari 2027". */
export const plainDay = (day: string) => formatDate(noon(day));

/** The current month and the ones before it, newest first, as "2027-01". */
export function recentMonths(today: string, count = 6): string[] {
  const [year = 0, month = 1] = today.split("-").map(Number);
  return Array.from({ length: count }, (_, back) => {
    const at = new Date(Date.UTC(year, month - 1 - back, 1));
    return at.toISOString().slice(0, 7);
  });
}
export const monthName = (month: string) =>
  formatMonthYear(new Date(`${month}-01T00:00:00Z`), { timeZone: "UTC" });

/** The whole share, rounded down so an incomplete class never reads 100%. */
export const share = (part: number, whole: number) =>
  whole ? `${Math.floor((part / whole) * 100)}%` : "–";

/** The school's day over every class that has been submitted. */
export function schoolTotals(classes: readonly Class[]) {
  const sum = { present: 0, sick: 0, excused: 0, unexcused: 0, all: 0, open: 0 };
  for (const { register: r } of classes) {
    if (!r) {
      sum.open += 1;
      continue;
    }
    sum.present += r.hadir;
    sum.sick += r.sakit;
    sum.excused += r.izin;
    sum.unexcused += r.alpa;
    sum.all += r.hadir + r.sakit + r.izin + r.alpa;
  }
  return sum;
}

/** Classes still to submit first, each group in name order. */
export const openFirst = (classes: readonly Class[]) =>
  classes.toSorted(
    (a, b) =>
      Number(!!a.register) - Number(!!b.register) ||
      a.name.localeCompare(b.name, "id", { numeric: true }),
  );

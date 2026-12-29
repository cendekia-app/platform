import { formatDate, formatMonthYear } from "./date";

/** Keep calendar-only values at noon in Jakarta. */
export const formatCalendarDay = (day: string) => formatDate(`${day}T12:00:00+07:00`);

/** A short month for narrow columns. */
export const formatShortDate = (iso: string) => formatDate(iso, { month: "short" });

export const formatCalendarMonth = (month: string) =>
  formatMonthYear(new Date(`${month}-01T00:00:00Z`), { timeZone: "UTC" });

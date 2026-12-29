import { formatDate } from "@cendekia/i18n";

/** Noon keeps the calendar day in every Indonesian time zone. */
const noon = (day: string) => new Date(`${day}T12:00:00+07:00`);

/** "Senin, 11 Januari 2027". */
export const longDay = (day: string) => formatDate(noon(day), { weekday: true });
/** "Senin, 11 Jan 2027", for a line that shares its row with a status. */
export const shortDay = (day: string) => formatDate(noon(day), { weekday: true, month: "short" });
/** "11 Januari 2027". */
export { formatCalendarDay as plainDay } from "@cendekia/i18n";
/** "11 Jan 2027", for a narrow column. */
export const shortPlainDay = (day: string) => formatDate(noon(day), { month: "short" });
export { formatDateTime as momentText } from "@cendekia/i18n";

import { formatDate, formatDateTime } from "@cendekia/i18n";

/** Noon keeps the calendar day in every Indonesian time zone. */
const noon = (day: string) => new Date(`${day}T12:00:00+07:00`);

/** "Senin, 11 Januari 2027". */
export const longDay = (day: string) => formatDate(noon(day), { weekday: true });
/** "Senin, 11 Jan 2027", for a line that shares its row with a status. */
export const shortDay = (day: string) => formatDate(noon(day), { weekday: true, month: "short" });
/** "11 Januari 2027". */
export const plainDay = (day: string) => formatDate(noon(day));
/** "11 Jan 2027", for a narrow column. */
export const shortPlainDay = (day: string) => formatDate(noon(day), { month: "short" });
export const momentText = (iso: string) => formatDateTime(new Date(iso));

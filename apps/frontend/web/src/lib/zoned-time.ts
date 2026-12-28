import { formatTime, type TimeZone } from "@cendekia/i18n";

import { asTimeZone } from "./pin-lock";

/** Indonesia keeps no summer time, so each zone has one offset. */
const offsets: Record<TimeZone, string> = {
  "Asia/Jakarta": "+07:00",
  "Asia/Makassar": "+08:00",
  "Asia/Jayapura": "+09:00",
};

/** The instant of a day and a clock time, as the school reads its own clock. */
export const instantOf = (day: string, clock: string, zone: TimeZone) =>
  `${day}T${clock}:00${offsets[zone]}`;

/** The clock time of an instant in the form a time input takes: "07:30". */
export const clockOf = (at: string, zone: TimeZone) =>
  formatTime(new Date(at), { timeZone: zone }).slice(0, 5).replace(".", ":");

/** The zone of this device, for a family that reads a time of the school at home. */
export const deviceZone = () => asTimeZone(Intl.DateTimeFormat().resolvedOptions().timeZone);

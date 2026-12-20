import { formatTime } from "@cendekia/i18n";

const zone = "Asia/Jakarta";
const day = new Intl.DateTimeFormat("id-ID", { timeZone: zone, dateStyle: "short" });
const date = new Intl.DateTimeFormat("id-ID", { timeZone: zone, day: "numeric", month: "short" });

/**
 * When a notice came, in the bell's short form: the time with its zone for a notice from today ("09.15 WIB"),
 * otherwise the day and month ("11 Des"), both in Western Indonesia Time.
 */
export function noticeTime(at: string, now: Date): string {
  const when = new Date(at);
  const minutes = Math.floor((now.getTime() - when.getTime()) / 60000);
  if (minutes >= 0 && minutes < 60)
    return new Intl.RelativeTimeFormat("id-ID", { numeric: "auto" }).format(-minutes, "minute");
  return day.format(when) === day.format(now) ? formatTime(when) : date.format(when);
}

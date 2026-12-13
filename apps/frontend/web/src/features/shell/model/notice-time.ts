const zone = "Asia/Jakarta";
const day = new Intl.DateTimeFormat("id-ID", { timeZone: zone, dateStyle: "short" });
const clock = new Intl.DateTimeFormat("id-ID", {
  timeZone: zone,
  hour: "2-digit",
  minute: "2-digit",
  hourCycle: "h23",
});
const date = new Intl.DateTimeFormat("id-ID", { timeZone: zone, day: "numeric", month: "short" });

/**
 * When a notice came, in the bell's short form: the time for a notice from today ("09.15"), otherwise the day and
 * month ("11 Des"), both in Western Indonesia Time.
 */
export function noticeTime(at: string, now: Date): string {
  const when = new Date(at);
  return day.format(when) === day.format(now) ? clock.format(when) : date.format(when);
}

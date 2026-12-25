import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

export const day = (iso: string) => formatDate(new Date(iso));

/** "1 sampai 5 Maret 2027", "28 Maret 2027 sampai 2 April 2027", one day alone, or a start without an end. */
export function period(first: string, last?: string) {
  if (!last) return m.hr_period_from({ first: day(first) });
  if (first === last) return day(first);
  const sameMonth = first.slice(0, 7) === last.slice(0, 7);
  return m.hr_period_range({
    first: sameMonth ? String(Number(first.slice(8))) : day(first),
    last: day(last),
  });
}

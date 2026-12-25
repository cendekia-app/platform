import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

export const day = (iso: string) => formatDate(new Date(iso));

/** "1 Maret 2027 sampai 5 Maret 2027", one day alone, or a start without an end. */
export function period(first: string, last?: string) {
  if (!last) return m.hr_period_from({ first: day(first) });
  return first === last ? day(first) : m.hr_period_range({ first: day(first), last: day(last) });
}

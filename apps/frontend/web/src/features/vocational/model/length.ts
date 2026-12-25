import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

type Period = { starts: string; ends: string };

/** Class XII: at least 736 lesson hours, or 16 effective weeks (Permendikdasmen 13/2025). */
const leastWeeks = 16;

const daysOf = ({ starts, ends }: Period) =>
  Math.round((Date.parse(ends) - Date.parse(starts)) / 86_400_000) + 1;

/** Full weeks, or days while it is shorter than one. */
export function lengthText(period: Period) {
  const days = daysOf(period);
  return days < 7
    ? m.voc_length_days({ count: formatNumber(days) })
    : m.voc_length_weeks({ count: formatNumber(Math.floor(days / 7)) });
}

/** How long the chosen period is, and what class XII needs while it is too short for that. */
export function lengthHint(period: Period) {
  if (!period.starts || !period.ends || period.ends < period.starts) return undefined;
  return daysOf(period) < leastWeeks * 7
    ? m.voc_length_short({ length: lengthText(period), least: formatNumber(leastWeeks) })
    : lengthText(period);
}

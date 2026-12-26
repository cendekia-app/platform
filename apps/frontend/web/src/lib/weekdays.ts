import { m } from "@cendekia/i18n/messages";

/** The name of an ISO weekday; Monday is 1. */
export const weekdayLabel = (day: number) =>
  [
    m.policy_day_1,
    m.policy_day_2,
    m.policy_day_3,
    m.policy_day_4,
    m.policy_day_5,
    m.policy_day_6,
    m.policy_day_7,
  ][day - 1]?.() ?? String(day);

/** "Senin–Jumat" for days in a row, "Senin, Rabu" for others. */
export function weekdaysText(days: readonly number[]) {
  const sorted = days.toSorted((a, b) => a - b);
  const [first, last] = [sorted[0]!, sorted.at(-1)!];
  return sorted.length > 2 && last - first === sorted.length - 1
    ? `${weekdayLabel(first)}–${weekdayLabel(last)}`
    : sorted.map(weekdayLabel).join(", ");
}

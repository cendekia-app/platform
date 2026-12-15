import { shift } from "@cendekia/ui/lib/calendar";

import type { Period } from "./period";

type DateRange = { from: string; to: string };
type AcademicRanges = Partial<Record<"semester" | "year", DateRange>>;

const MS_PER_DAY = 86_400_000;

/** Validate an ISO civil day and give it a timezone-free ordinal for day counts. */
function dayNumber(iso?: string): number | null {
  if (!iso || !/^\d{4}-\d{2}-\d{2}$/.test(iso)) return null;
  const at = new Date(`${iso}T00:00:00Z`);
  if (!Number.isFinite(at.getTime()) || at.toISOString().slice(0, 10) !== iso) return null;
  return at.getTime() / MS_PER_DAY;
}

function chooseDates(
  period: Period,
  today: string,
  todayDay: number,
  academic: AcademicRanges,
): Partial<DateRange> | null {
  switch (period.key) {
    case "today":
      return { from: today, to: today };
    case "7d":
      return { from: shift(today, { days: -6 }), to: today };
    case "30d":
      return { from: shift(today, { days: -29 }), to: today };
    case "month":
      return { from: `${today.slice(0, 7)}-01`, to: today };
    case "semester":
    case "year": {
      const bounds = academic[period.key];
      const end = dayNumber(bounds?.to);
      return bounds && end !== null && end >= todayDay ? { from: bounds.from, to: today } : null;
    }
    case "custom":
      return { from: period.from, to: period.to };
    default:
      return null;
  }
}

/**
 * Resolve inclusive civil dates using the same local ISO day the picker shows.
 * Presets end today; academic presets need the caller's calendar. The demo
 * comparison default is the immediately preceding span of equal calendar days.
 */
export function resolvePeriodRange(
  period: Period,
  today: string,
  academic: AcademicRanges = {},
): { current: DateRange; prior: DateRange | null } | null {
  const todayDay = dayNumber(today);
  if (todayDay === null) return null;
  const { from, to } = chooseDates(period, today, todayDay, academic) ?? {};
  if (!from || !to) return null;
  const firstDay = dayNumber(from);
  const lastDay = dayNumber(to);
  if (firstDay === null || lastDay === null || firstDay > lastDay || lastDay > todayDay)
    return null;

  const current = { from, to };
  if (!period.compare) return { current, prior: null };
  const span = lastDay - firstDay + 1;
  const prior = { from: shift(from, { days: -span }), to: shift(from, { days: -1 }) };
  return { current, prior };
}

import { shift } from "@cendekia/ui/lib/calendar";

import type { Period } from "./period";

type DateRange = { from: string; to: string };
type AcademicRanges = Partial<Record<"semester" | "year", DateRange>>;

const MS_PER_DAY = 86_400_000;
export const MAX_CUSTOM_PERIOD_DAYS = 366;

/** Validate an ISO civil day and give it a timezone-free ordinal for day counts. */
function dayNumber(iso?: string): number | null {
  if (!iso || !/^\d{4}-\d{2}-\d{2}$/.test(iso)) return null;
  const at = new Date(`${iso}T00:00:00Z`);
  if (!Number.isFinite(at.getTime()) || at.toISOString().slice(0, 10) !== iso) return null;
  return at.getTime() / MS_PER_DAY;
}

type CustomRangeValidation =
  | { error: "incomplete" | "invalid" | "too-long" }
  | { error: null; current: DateRange; days: number };

/** Validate the custom draft and adapter input identically before expanding either series. */
export function validateCustomRange(
  from: string | undefined,
  to: string | undefined,
  today: string,
): CustomRangeValidation {
  if (!from || !to) return { error: "incomplete" };
  const first = dayNumber(from);
  const last = dayNumber(to);
  const boundary = dayNumber(today);
  if (first === null || last === null || boundary === null || first > last || last > boundary)
    return { error: "invalid" };
  const days = last - first + 1;
  if (days > MAX_CUSTOM_PERIOD_DAYS) return { error: "too-long" };
  return { error: null, current: { from, to }, days };
}

/** Step a validated civil day without Date.UTC’s special treatment of years 0–99. */
export function shiftCivilDay(isoDate: string, days: number): string {
  const at = new Date(`${isoDate}T00:00:00Z`);
  at.setUTCDate(at.getUTCDate() + days);
  return at.toISOString().slice(0, 10);
}

function withComparison(current: DateRange, days: number, compare: boolean) {
  if (!compare) return { current, prior: null };
  const from = shiftCivilDay(current.from, -days);
  const to = shiftCivilDay(current.from, -1);
  const prior = dayNumber(from) !== null && dayNumber(to) !== null ? { from, to } : null;
  return { current, prior };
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
  if (period.key === "custom") {
    const selected = validateCustomRange(period.from, period.to, today);
    return selected.error === null
      ? withComparison(selected.current, selected.days, period.compare)
      : null;
  }
  const todayDay = dayNumber(today);
  if (todayDay === null) return null;
  const { from, to } = chooseDates(period, today, todayDay, academic) ?? {};
  if (!from || !to) return null;
  const firstDay = dayNumber(from);
  const lastDay = dayNumber(to);
  if (firstDay === null || lastDay === null || firstDay > lastDay || lastDay > todayDay)
    return null;

  return withComparison({ from, to }, lastDay - firstDay + 1, period.compare);
}

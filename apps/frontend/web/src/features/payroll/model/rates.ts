import type { SchoolPayRates } from "@cendekia/api-client/payroll";

/**
 * BPJS sets the wage ceiling and the regions set the minimum wage every year, so rates that began in an earlier year are
 * worth a look.
 */
export const ratesDue = (school: readonly SchoolPayRates[], today: string) =>
  school[0] !== undefined && school[0].month.slice(0, 4) < today.slice(0, 4);

/** The first months new rates can have: from January this year up to next January, without those that exist. */
export function rateMonths(school: readonly SchoolPayRates[], today: string): string[] {
  const year = Number(today.slice(0, 4));
  const all = Array.from(
    { length: 12 },
    (_, index) => `${year}-${String(index + 1).padStart(2, "0")}`,
  );
  const taken = new Set(school.map(({ month }) => month));
  return [...all, `${year + 1}-01`, `${year + 1}-02`].filter((month) => !taken.has(month));
}

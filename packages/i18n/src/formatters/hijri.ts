/**
 * Hijri dates by the ministry's calendar. The first day of a month is announced, not computed, so it comes from a list
 * (docs/specs/0062). A day outside the list has no Hijri date here.
 */

/** Months in a row, from Rajab 1447. Add the next year when the ministry publishes it. */
const STARTS = [
  "2025-12-21",
  "2026-01-20",
  "2026-02-19",
  "2026-03-21",
  "2026-04-19",
  "2026-05-18",
  "2026-06-16",
  "2026-07-16",
  "2026-08-14",
  "2026-09-13",
  "2026-10-12",
  "2026-11-11",
  "2026-12-10",
  "2027-01-09",
  "2027-02-08",
  "2027-03-10",
  "2027-04-08",
  "2027-05-08",
  "2027-06-06",
  "2027-07-06",
  "2027-08-04",
  "2027-09-02",
  "2027-10-02",
  "2027-10-31",
  "2027-11-30",
  "2027-12-29",
];
const FIRST = { year: 1447, month: 7 };
/** The month after the last one is unknown, so only the days every month has are sure. */
const SHORTEST_MONTH = 29;

const MONTHS = [
  "Muharam",
  "Safar",
  "Rabiul Awal",
  "Rabiul Akhir",
  "Jumadil Awal",
  "Jumadil Akhir",
  "Rajab",
  "Syakban",
  "Ramadan",
  "Syawal",
  "Zulkaidah",
  "Zulhijah",
];

export interface HijriDate {
  day: number;
  /** 1 for Muharam to 12 for Zulhijah. */
  month: number;
  year: number;
}

const dayNumber = (iso: string) => Date.parse(`${iso}T00:00:00Z`) / 86_400_000;
const starts = STARTS.map(dayNumber);

/**
 * The Hijri date of a calendar day ("2026-12-25"), or null when the list does not reach it. A school that begins its
 * months a day before the ministry passes 1, one that begins a day after passes -1.
 */
export function hijriDate(iso: string, ahead = 0): HijriDate | null {
  const day = dayNumber(iso) + ahead;
  const index = starts.findLastIndex((start) => start <= day);
  const start = starts[index];
  if (start === undefined) return null;
  if (index === starts.length - 1 && day - start >= SHORTEST_MONTH) return null;
  const months = FIRST.month - 1 + index;
  return {
    day: day - start + 1,
    month: (months % 12) + 1,
    year: FIRST.year + Math.floor(months / 12),
  };
}

/** "Rajab 1448 H". */
export const formatHijriMonth = ({ month, year }: HijriDate) => `${MONTHS[month - 1]} ${year} H`;

/** "15 Rajab 1448 H". */
export const formatHijri = (date: HijriDate) => `${date.day} ${formatHijriMonth(date)}`;

import { formatNumber, formatRupiah } from "@cendekia/i18n";

import type { FoundationOverview, SchoolOverview } from "./dashboard-repository";

/** a as a share of b, in percent with one decimal; 0 when b is 0. */
export const pct = (a: number, b: number) => (b ? Math.round((a / b) * 1000) / 10 : 0);

/** "96,4%": a percentage with at most one decimal, the Indonesian way. */
export const formatPct = (v: number) =>
  `${v.toLocaleString("id-ID", { maximumFractionDigits: 1 })}%`;

/** The heatmap rows for attendance per rombel: one row per tingkat, one cell per rombel. */
export const attendanceHeat = (o: SchoolOverview) =>
  o.attendance.byClass.map((g) => ({
    name: g.grade,
    data: g.rombels.map((r) => ({ x: r.mark, y: r.value })),
  }));

export const rombelCount = (o: SchoolOverview) =>
  o.attendance.byClass.reduce((t, g) => t + g.rombels.length, 0);

/** The mean of the per-tingkat averages, rounded; 0 without grades. */
export const schoolAverage = (o: SchoolOverview) =>
  o.grades.length ? Math.round(o.grades.reduce((t, g) => t + g.value, 0) / o.grades.length) : 0;

/** The period's mean daily attendance, one decimal. */
export const meanAttendance = (o: SchoolOverview) => {
  const days = o.attendance.daily;
  return days.length
    ? Math.round((days.reduce((t, d) => t + d.value, 0) / days.length) * 10) / 10
    : 0;
};

/** How many items wait across the queue rows shown. */
export const waitingCount = (queue: readonly { count: number }[]) =>
  queue.reduce((s, q) => s + q.count, 0);

/** Foundation totals across its institutions. */
export function foundationTotals(o: FoundationOverview) {
  const sum = (pick: (i: FoundationOverview["institutions"][number]) => number) =>
    o.institutions.reduce((t, i) => t + pick(i), 0);
  const balance = sum((i) => i.balance);
  const billing = o.institutions.map((i) => i.billingPaid);
  return {
    balance,
    students: sum((i) => i.students),
    staff: sum((i) => i.staff),
    overdue60: sum((i) => i.overdue60),
    closed: o.institutions.filter((i) => i.closedAt !== null).length,
    highest: o.institutions.find((i) => i.billingPaid === Math.max(...billing)),
    lowest: o.institutions.find((i) => i.billingPaid === Math.min(...billing)),
    open: o.institutions.filter((i) => i.closedAt === null),
    share: (value: number) => (balance ? Math.round((value / balance) * 100) : 0),
  };
}

/** "November" for an ISO month "2026-11". */
export const monthName = (isoMonth: string) =>
  new Intl.DateTimeFormat("id-ID", { month: "long", timeZone: "UTC" }).format(
    new Date(`${isoMonth}-01`),
  );

/** "19 Des" for an ISO date. */
export const shortDate = (isoDate: string) =>
  new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short", timeZone: "UTC" }).format(
    new Date(isoDate),
  );

/** "Kamis" for an ISO date. */
export const weekdayName = (isoDate: string) =>
  new Intl.DateTimeFormat("id-ID", { weekday: "long", timeZone: "UTC" }).format(new Date(isoDate));

/** 12 for "2026-11-12". */
export const dayOfMonth = (isoDate: string) => Number(isoDate.slice(8, 10));

/**
 * The foundation summary as a document table: one row per institution, the figures the page shows, written the way
 * the page writes them ("1.284", "Rp1.250.000", "96,4%"), since Word and PDF print each cell as it is given.
 */
export function foundationTable(o: FoundationOverview, header: string[]) {
  return {
    header,
    rows: o.institutions.map((i) => [
      i.name,
      formatNumber(i.students),
      formatRupiah(i.balance),
      formatPct(i.billingPaid),
      `${i.reportCards.ready}/${i.reportCards.classes}`,
      formatRupiah(i.overdue60),
    ]),
  };
}

import { formatNumber, formatRupiah } from "@cendekia/i18n";

import type { FoundationOverview, InstitutionPulse, SchoolOverview } from "./dashboard-repository";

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

/** Sum only available values, keeping a valid zero distinct from no figures. */
function availableSum<T>(rows: readonly T[], pick: (row: T) => number | null): number | null {
  let total: number | null = null;
  for (const row of rows) {
    const value = pick(row);
    if (value !== null) total = (total ?? 0) + value;
  }
  return total;
}

/** The cohorts and totals for the foundation homepage use the same availability as its export. */
export function foundationTotals(o: FoundationOverview) {
  const savings = o.institutions.filter(
    (i): i is InstitutionPulse & { balance: number } => i.balance !== null,
  );
  const billing = o.institutions.filter(
    (i): i is InstitutionPulse & { billingPaid: number } => i.billingPaid !== null,
  );
  const reportCards = o.institutions.filter(
    (i): i is InstitutionPulse & { reportCards: NonNullable<InstitutionPulse["reportCards"]> } =>
      i.reportCards !== null,
  );
  const overdue = o.institutions.filter(
    (i): i is InstitutionPulse & { overdue60: number } => i.overdue60 !== null,
  );
  const balance = availableSum(savings, (i) => i.balance);
  const billingStudents = billing.reduce((t, i) => t + i.students, 0);
  const attendance = o.institutions.filter(
    (i): i is InstitutionPulse & { attendance: number } => i.attendance !== null,
  );
  const attendanceStudents = attendance.reduce((t, i) => t + i.students, 0);
  const extremes = billing.reduce<{
    highest?: (typeof billing)[number];
    lowest?: (typeof billing)[number];
  }>(
    (acc, i) => ({
      highest: acc.highest && acc.highest.billingPaid >= i.billingPaid ? acc.highest : i,
      lowest: acc.lowest && acc.lowest.billingPaid <= i.billingPaid ? acc.lowest : i,
    }),
    {},
  );
  return {
    savings,
    reportCards,
    overdue,
    balance,
    students: o.institutions.reduce((t, i) => t + i.students, 0),
    staff: o.institutions.reduce((t, i) => t + i.staff, 0),
    overdue60: availableSum(overdue, (i) => i.overdue60),
    billingPaid:
      billingStudents === 0
        ? null
        : Math.round(billing.reduce((t, i) => t + i.billingPaid * i.students, 0) / billingStudents),
    attendanceToday:
      attendanceStudents === 0
        ? null
        : Math.round(
            (attendance.reduce((t, i) => t + i.attendance * i.students, 0) * 10) /
              attendanceStudents,
          ) / 10,
    closed: savings.filter((i) => i.closedAt !== null).length,
    ...extremes,
    open: savings.filter((i) => i.closedAt === null),
    share: (value: number) => (balance ? Math.round((value / balance) * 100) : 0),
  };
}

/** "November" for an ISO month "2026-11". */
export const monthName = (isoMonth: string) =>
  new Intl.DateTimeFormat("id-ID", { month: "long", timeZone: "UTC" }).format(
    new Date(`${isoMonth}-01`),
  );

const monthAndYear = new Intl.DateTimeFormat("id-ID", {
  month: "long",
  year: "numeric",
  timeZone: "UTC",
});

/** "November 2026" for an ISO month. */
export const monthYearName = (isoMonth: string) => monthAndYear.format(new Date(`${isoMonth}-01`));

// An ISO civil day is parsed at UTC midnight. Keep UTC here after scope resolves the Jakarta day.
const shortDay = new Intl.DateTimeFormat("id-ID", {
  day: "numeric",
  month: "short",
  timeZone: "UTC",
});

/** "19 Des" for an ISO date. */
export const shortDate = (isoDate: string) => shortDay.format(new Date(isoDate));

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
      i.balance === null ? "" : formatRupiah(i.balance),
      i.billingPaid === null ? "" : formatPct(i.billingPaid),
      i.reportCards === null ? "" : `${i.reportCards.ready}/${i.reportCards.classes}`,
      i.overdue60 === null ? "" : formatRupiah(i.overdue60),
    ]),
  };
}

import { formatIsoDate } from "@cendekia/i18n";
import { shift } from "@cendekia/ui/lib/calendar";

import type { FoundationOverview, SchoolOverview } from "~/features/dashboards";
import type { SchoolAttendance } from "~/features/dashboards/model/dashboard-repository";
import { shortDate } from "~/features/dashboards/model/overview-figures";
import type { Period } from "~/features/dashboards/model/period";
import { resolvePeriodRange, shiftCivilDay } from "~/features/dashboards/model/period-range";
import { SCHOOL_BLOCKS } from "~/features/dashboards/model/school-blocks";
import { isEntitled } from "~/features/shell/model/entitlements";

import {
  academicRangesOn,
  demoAcademicCalendar,
  demoReportCardSnapshot,
  type DemoAcademicCalendar,
  type DemoReportCardSnapshot,
} from "./dashboard-academics";
import { createRandom, type Random } from "./random";
import { balanceOf } from "./savings";
import type { DemoData } from "./seed";
import { entitlementsOf } from "./shell";

/**
 * The dashboards in the demo: counts (pupils, rombel, staff, savings balances) come from the seeded records, and the
 * figures no demo module records yet (attendance, fees, grades, admissions, BOS) are drawn from a stream seeded by the
 * unit, so every load shows the same synthetic school. Dates follow the clock passed in.
 */

const FEE = 350_000;
const pad = (n: number) => String(n).padStart(2, "0");
const isoDay = (d: Date) => `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
const isoMonth = (d: Date) => isoDay(d).slice(0, 7);
const addDays = (d: Date, days: number) =>
  new Date(d.getFullYear(), d.getMonth(), d.getDate() + days);
/** A share in percent with one decimal, drawn between lo and hi. */
const share = (r: Random, lo: number, hi: number) =>
  Math.round((lo + r.next() * (hi - lo)) * 10) / 10;

const streamOf = (unitId: string) => createRandom(1001).fork(unitId);

function unitCounts(data: DemoData, unitId: string) {
  const students = data.students.filter((s) => s.unitId === unitId);
  const ids = new Set(students.map((s) => s.id));
  const accounts = data.savingsAccounts.filter((a) => ids.has(a.studentId));
  const balances = accounts.map((a) => balanceOf(data, a.id));
  return {
    students: students.length,
    staff: data.staff.filter((s) => s.unitId === unitId).length,
    classGroups: data.classGroups.filter((c) => c.unitId === unitId),
    balance: balances.reduce((t, b) => t + b, 0),
    saving: accounts.length
      ? Math.round((balances.filter((b) => b > 0).length / accounts.length) * 100)
      : 0,
  };
}

function attendanceOf(
  r: Random,
  data: DemoData,
  unitId: string,
  students: number,
  trend: Pick<SchoolAttendance, "period" | "daily" | "trendChange">,
) {
  const absent = r.int(4) + 1;
  const sick = r.int(6) + 2;
  const permit = r.int(4) + 1;
  const groups = Map.groupBy(
    data.classGroups.filter((c) => c.unitId === unitId),
    (c) => c.gradeLevel,
  );
  return {
    today: { present: students - absent - sick - permit, total: students, sick, permit, absent },
    ...trend,
    byClass: [...groups].map(([grade, rombels]) => ({
      grade,
      rombels: rombels.map((c) => ({
        mark: c.name.slice(-1),
        value: Math.round(share(r, 90, 99)),
      })),
    })),
  };
}

/** Demo observations are deterministic by unit and civil date, not by the selected window. */
function attendanceTrend(
  unitId: string,
  period: Period,
  today: string,
  calendar: DemoAcademicCalendar,
) {
  const r = streamOf(unitId).fork("daily-attendance");
  const dates = resolvePeriodRange(period, today, academicRangesOn(calendar, today));
  if (!dates) {
    if (period.key === "custom") return { period: null, trendChange: null, daily: null };
    // No active term covers this day. Keep the demo snapshot without a period label or delta.
    return {
      period: null,
      trendChange: null,
      daily: Array.from({ length: 20 }, (_, i) => ({
        label: String(i + 1),
        value: share(r, 93.8, 97.4),
        prior: null,
      })),
    };
  }

  const valueOn = (day: string) => share(r.fork(day), 93.8, 97.4);
  const { current, prior } = dates;
  const acrossYears = current.from.slice(0, 4) !== current.to.slice(0, 4);
  const daily: NonNullable<SchoolAttendance["daily"]> = [];
  let priorDay = prior?.from;
  for (let day = current.from; ; day = shiftCivilDay(day, 1)) {
    daily.push({
      label: acrossYears ? `${shortDate(day)} ${day.slice(0, 4)}` : shortDate(day),
      value: valueOn(day),
      prior: priorDay ? valueOn(priorDay) : null,
    });
    if (day === current.to) break;
    if (priorDay) priorDay = shiftCivilDay(priorDay, 1);
  }

  const delta = daily.reduce((sum, d) => (d.prior === null ? sum : sum + d.value - d.prior), 0);
  return {
    period,
    daily,
    trendChange: prior ? Math.round((delta / daily.length) * 10) / 10 : null,
  };
}

/** The decisions waiting for the principal, each from the module that raises it. */
const QUEUE: SchoolOverview["queue"] = [
  {
    id: "relief",
    time: "08.40",
    title: "Keringanan biaya",
    meta: "Diteruskan bendahara",
    module: "finance",
    part: "fees",
    route: "/billing/relief",
    count: 3,
  },
  {
    id: "leave",
    time: "09.05",
    title: "Cuti guru",
    meta: "Diajukan Kepegawaian",
    module: "hr",
    route: "/hris/leave",
    count: 1,
  },
  {
    id: "report-cards",
    time: "09.30",
    title: "Pengesahan rapor",
    meta: "Dari wali kelas",
    module: "grading",
    route: "/assessment/report-cards",
    count: 5,
  },
  {
    id: "letters",
    time: "10.10",
    title: "Surat keluar",
    meta: "Menunggu tanda tangan",
    module: "administration",
    route: "/administration/letters",
    count: 2,
  },
  {
    id: "purpose",
    time: "11.00",
    title: "Pembayaran study tour",
    meta: "Diajukan bendahara",
    module: "finance",
    part: "savings",
    route: "/approvals",
    count: 1,
  },
];

/** One unit's overview for the principal's Ringkasan. */
export function schoolOverviewOf(
  data: DemoData,
  unitId: string,
  now: Date,
  period: Period,
  calendar = demoAcademicCalendar,
): SchoolOverview {
  const r = streamOf(unitId);
  const c = unitCounts(data, unitId);
  const billed = c.students * FEE;
  const owing = Math.round(c.students * share(r, 0.12, 0.2));
  const gradeLevels = [...new Set(c.classGroups.map((g) => g.gradeLevel))];
  const ceiling = c.students * 900_000;
  const bought = entitlementsOf(data.units.filter((u) => u.id === unitId));
  const attendance = isEntitled(bought, SCHOOL_BLOCKS.attendance)
    ? attendanceOf(
        r,
        data,
        unitId,
        c.students,
        attendanceTrend(unitId, period, formatIsoDate(now), calendar),
      )
    : null;
  if (!attendance) {
    // The Today counts take three draws and the heatmap one per rombel. Keep the later
    // BOS and grade figures stable without generating attendance or evaluating its range.
    for (let i = 0; i < 3 + c.classGroups.length; i++) r.next();
  }
  return {
    month: isoMonth(now),
    attendance,
    billing: {
      billed,
      paid: (c.students - owing) * FEE,
      overdue60: Math.round(owing * 0.4) * FEE,
      paidCount: c.students - owing,
      change: 2.4,
    },
    reportCards: {
      ready: Math.round(c.classGroups.length * 0.4),
      classes: c.classGroups.length,
      publish: isoDay(addDays(now, 10)),
    },
    staff: { present: c.staff - 2, total: c.staff, leave: 1, duty: 1 },
    admissions: {
      applicants: Math.round(c.students / 5),
      quota: Math.round(c.students / 6),
      verified: Math.round(c.students / 7),
      closes: isoDay(addDays(now, 45)),
      change: 8.5,
    },
    savings: { balance: c.balance, participation: c.saving, difference: 0, change: 1.4 },
    bos: { ceiling, spent: Math.round(ceiling * share(r, 0.55, 0.7)) },
    grades: gradeLevels.map((label) => ({ label, value: Math.round(share(r, 76, 88)) })),
    queue: QUEUE,
    agenda: [
      {
        id: "supervision",
        date: isoDay(addDays(now, 1)),
        time: "08.00",
        title: "Supervisi kelas",
        status: "Terjadwal",
        place: "Ruang kelas",
      },
      {
        id: "staff-meeting",
        date: isoDay(addDays(now, 2)),
        time: "13.00",
        title: "Rapat dewan guru",
        status: "Terjadwal",
        place: "Ruang guru",
      },
      {
        id: "contest",
        date: isoDay(addDays(now, 3)),
        time: "07.30",
        title: "Lomba mewarnai antarkelas",
        status: "Baru",
        place: "Aula",
      },
    ],
  };
}

const MONTHS = ["Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"];

/** The foundation's overview across its units. */
export function foundationOverviewOf(
  data: DemoData,
  now: Date,
  snapshot: DemoReportCardSnapshot = demoReportCardSnapshot,
): FoundationOverview {
  const institutions = data.units.map((u, i) => {
    const r = streamOf(u.id);
    const c = unitCounts(data, u.id);
    const classes = c.classGroups.length;
    const bought = entitlementsOf([u]);
    const savings = isEntitled(bought, SCHOOL_BLOCKS.savings);
    const fees = isEntitled(bought, SCHOOL_BLOCKS.billing);
    const attendance = share(r, 93.5, 97);
    const billingPaid = Math.round(share(r, 74, 92));
    const overdue60 = Math.round(c.students * share(r, 0.04, 0.08)) * FEE;
    const { schoolYear, semester } = snapshot.term;
    const readiness = r.fork(`report-cards:${schoolYear}:${semester}`);
    const reportCards = { ready: Math.round(classes * share(readiness, 0.35, 1)), classes };
    return {
      id: u.id,
      name: u.name,
      level: u.level.toUpperCase(),
      students: c.students,
      staff: c.staff,
      balance: savings ? c.balance : null,
      attendance: isEntitled(bought, SCHOOL_BLOCKS.attendance) ? attendance : null,
      billingPaid: fees ? billingPaid : null,
      overdue60: fees ? overdue60 : null,
      reportCards: isEntitled(bought, SCHOOL_BLOCKS.reportCards) ? reportCards : null,
      closedAt: savings && i !== 0 ? `14.${pad(10 + i * 7)}` : null,
    };
  });
  const snapshotOn = formatIsoDate(now);
  const month = snapshotOn.slice(0, 7);
  // Keep the existing demo illustration. The newest column is the balance the cards show, not a closed month.
  const monthly = Array.from({ length: 6 }, (_, k) => {
    const monthStart = shift(`${month}-01`, { months: k - 5 });
    const scale = 0.75 + (0.25 * k) / 5;
    return {
      label: MONTHS[Number(monthStart.slice(5, 7)) - 1] ?? "",
      ...Object.fromEntries(
        institutions.flatMap((i) =>
          i.balance === null ? [] : [[i.id, Math.round(i.balance * scale)]],
        ),
      ),
    };
  });
  return {
    snapshotOn,
    month,
    reportCardTerm: institutions.some((i) => i.reportCards !== null) ? snapshot.term : null,
    institutions,
    balanceChange: institutions.every((i) => i.balance !== null) ? 1.8 : null,
    billingChange: institutions.every((i) => i.billingPaid !== null) ? 1.9 : null,
    studentsChange: 1.2,
    closeBy: "15.00",
    monthly,
    certifiedTeachers: {
      certified: Math.round(institutions.reduce((t, i) => t + i.staff, 0) * 0.71),
      total: institutions.reduce((t, i) => t + i.staff, 0),
    },
  };
}

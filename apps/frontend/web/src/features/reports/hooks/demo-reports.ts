import { m } from "@cendekia/i18n/messages";
import { getLocale } from "@cendekia/i18n/runtime";

import type {
  ReconciliationSnapshot,
  ReportsRepository,
  ReportsSnapshot,
  WeeklyReportSnapshot,
} from "../model/reports-repository";

function reportDate(
  iso: string,
  options: Intl.DateTimeFormatOptions = { year: "numeric", month: "long", day: "numeric" },
) {
  return new Intl.DateTimeFormat(getLocale(), { timeZone: "Asia/Jakarta", ...options }).format(
    new Date(iso),
  );
}
function demoReports(): ReportsSnapshot {
  return {
    updatedTime: "13.40",
    todayLabel: reportDate("2026-11-09", {
      weekday: "long",
      day: "numeric",
      month: "long",
      year: "numeric",
    }),
    dailyClosed: false,
    openingBalance: 2_150_000,
    openingHint: m.reports_opening_hint(),
    dailyLines: [
      {
        key: "deposits",
        label: m.reports_kpi_deposits(),
        hint: m.reports_deposit_hint(),
        amount: 2_865_000,
      },
      {
        key: "withdrawals",
        label: m.reports_paid(),
        hint: m.reports_single(),
        amount: -250_000,
      },
      {
        key: "bank",
        label: m.reports_bank(),
        hint: "BSI •••4471, 11.30",
        amount: -3_000_000,
      },
    ],
    gradeFlows: [
      { grade: m.reports_grade({ grade: "1" }), deposits: 1_620_000, spend: 1_240_000 },
      { grade: m.reports_grade({ grade: "2" }), deposits: 1_960_000, spend: 1_385_000 },
      { grade: m.reports_grade({ grade: "3" }), deposits: 2_140_000, spend: 2_410_000 },
      { grade: m.reports_grade({ grade: "4" }), deposits: 2_435_000, spend: 1_525_000 },
      { grade: m.reports_grade({ grade: "5" }), deposits: 2_150_000, spend: 1_410_000 },
      { grade: m.reports_grade({ grade: "6" }), deposits: 2_440_000, spend: 1_340_000 },
    ],
    items: [
      {
        id: "daily",
        title: m.reports_daily_title(),
        description: m.reports_daily_desc(),
        period: m.reports_daily_period(),
        updatedAt: "13.40",
      },
      {
        id: "class",
        title: m.reports_class_title(),
        description: m.reports_class_desc(),
        period: m.reports_class_period(),
        updatedAt: "13.30",
      },
      {
        id: "balance",
        title: m.reports_balance_title(),
        description: m.reports_balance_desc(),
        period: m.reports_balance_period(),
        updatedAt: "13.40",
      },
      {
        id: "costs",
        title: m.reports_costs_title(),
        description: m.reports_costs_desc(),
        period: m.reports_costs_period(),
        updatedAt: m.reports_yesterday(),
      },
    ],
    summaries: {
      week: {
        deposits: 2_865_000,
        depositsFoot: reportDate("2026-11-09", {
          weekday: "long",
          day: "numeric",
          month: "short",
        }).replace(",", ""),
        withdrawals: 250_000,
        withdrawalsFoot: m.reports_week_paid(),
        activeStudents: 455,
        totalStudents: 641,
      },
      month: {
        deposits: 12_745_000,
        depositsFoot: m.reports_month_range(),
        withdrawals: 920_000,
        withdrawalsFoot: m.reports_month_paid(),
        activeStudents: 455,
        totalStudents: 641,
      },
    },
  };
}

function demoReconciliation(): ReconciliationSnapshot {
  return {
    asOf: reportDate("2026-11-06", {
      weekday: "long",
      day: "numeric",
      month: "long",
      year: "numeric",
    }),
    lockedBy: "Sri Rahayu",
    lockedAt: "14.52",
    savings: 184_455_000,
    payables: 6_270_000,
    suspense: 0,
    safeCounted: 2_150_000,
    bank: 188_575_000,
    staffCash: 0,
    staffReceivables: 0,
    dormantAccounts: [
      {
        id: "dormant-3",
        studentName: "Nadia Kusuma",
        classCode: m.reports_grade({ grade: "3A" }),
        lastActivity: reportDate("2026-07-19"),
        balance: 310_000,
      },
      {
        id: "dormant-2",
        studentName: "Bagas Pratama",
        classCode: m.reports_grade({ grade: "6B" }),
        lastActivity: reportDate("2026-07-28"),
        balance: 95_000,
      },
      {
        id: "dormant-1",
        studentName: "Alya Putri Rahmawati",
        classCode: m.reports_grade({ grade: "4A" }),
        lastActivity: reportDate("2026-08-04"),
        balance: 185_000,
      },
    ],
  };
}

function demoWeeklyReport(): WeeklyReportSnapshot {
  return {
    period: m.reports_week_range(),
    generatedAt: reportDate("2026-11-09T05:00:00+07:00", {
      weekday: "long",
      day: "numeric",
      month: "short",
      hour: "numeric",
      minute: "numeric",
    }),
    rows: [
      {
        id: "staff-1",
        staffName: "Budi Santoso",
        role: m.reports_teacher({ grade: "5B" }),
        reversals: 1,
        reversalAmount: 50_000,
        corrections: 1,
        mismatches: 1,
        pinFailures: 0,
        lateHandovers: 1,
      },
      {
        id: "staff-2",
        staffName: "Andi Pratama",
        role: m.reports_teller(),
        reversals: 1,
        reversalAmount: 25_000,
        corrections: 0,
        mismatches: 0,
        pinFailures: 1,
        lateHandovers: 0,
      },
      {
        id: "staff-3",
        staffName: "Ratna Sari",
        role: m.reports_teacher({ grade: "4B" }),
        reversals: 0,
        reversalAmount: 0,
        corrections: 1,
        mismatches: 0,
        pinFailures: 0,
        lateHandovers: 0,
      },
      {
        id: "staff-4",
        staffName: "Dewi Kartika",
        role: m.reports_teacher({ grade: "5A" }),
        reversals: 0,
        reversalAmount: 0,
        corrections: 0,
        mismatches: 0,
        pinFailures: 0,
        lateHandovers: 0,
      },
      {
        id: "staff-5",
        staffName: "Agus Salim",
        role: m.reports_teacher({ grade: "2A" }),
        reversals: 0,
        reversalAmount: 0,
        corrections: 0,
        mismatches: 0,
        pinFailures: 0,
        lateHandovers: 0,
      },
    ],
  };
}

export const demoReportsRepository: ReportsRepository = {
  readReports: () => Promise.resolve(demoReports()),
  readReconciliation: () => Promise.resolve(demoReconciliation()),
  readWeeklyReport: () => Promise.resolve(demoWeeklyReport()),
};

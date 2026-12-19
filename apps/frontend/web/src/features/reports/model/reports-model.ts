import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

import type { ExportTable } from "~/lib/spreadsheet";

import type {
  DailyCashLine,
  GradeCashFlow,
  ReconciliationSnapshot,
  ReportsSnapshot,
  WeeklyReportSnapshot,
  WeeklyStaffRow,
} from "./reports-repository";

export function formatSignedRupiah(amount: number): string {
  return amount > 0 ? `+${formatRupiah(amount)}` : formatRupiah(amount);
}

/** Expected safe balance: opening plus signed daily lines (integer rupiah). */
export function computeDailyExpected(
  openingBalance: number,
  lines: readonly DailyCashLine[],
): number {
  return lines.reduce((sum, line) => sum + line.amount, openingBalance);
}

export function computeNetGradeFlow(grades: readonly GradeCashFlow[]): number {
  return grades.reduce((sum, g) => sum + (g.deposits - g.spend), 0);
}

export function computeParticipationPercent(active: number, total: number): number {
  if (total <= 0) return 0;
  return Math.round((active / total) * 100);
}

export interface ReconciliationTotals {
  readonly owed: number;
  readonly held: number;
  readonly difference: number;
  readonly balanced: boolean;
}

/** Reconciliation invariant (spec 0014 FR-007): held (safe + bank + staff assets) minus owed (savings + payables + suspense). */
export function computeReconciliationTotals(
  snapshot: ReconciliationSnapshot,
): ReconciliationTotals {
  const owed = snapshot.savings + snapshot.payables + snapshot.suspense;
  const held =
    snapshot.safeCounted + snapshot.bank + snapshot.staffCash + snapshot.staffReceivables;
  const difference = held - owed;
  return { owed, held, difference, balanced: difference === 0 };
}

export function countStaffSignals(row: WeeklyStaffRow): number {
  return row.reversals + row.corrections + row.mismatches + row.lateHandovers + row.pinFailures;
}

/** Spec 0014 UX-004: staff with any signal come first, most signals on top. */
export function sortWeeklyRows(rows: readonly WeeklyStaffRow[]): WeeklyStaffRow[] {
  return rows.toSorted((a, b) => countStaffSignals(b) - countStaffSignals(a));
}

export function buildDailyPreviewExportTable(snapshot: ReportsSnapshot): ExportTable {
  const expected = computeDailyExpected(snapshot.openingBalance, snapshot.dailyLines);
  return {
    header: [m.reports_item(), m.reports_detail(), m.reports_amount()],
    rows: [
      [m.reports_daily_opening(), snapshot.openingHint, formatRupiah(snapshot.openingBalance)],
      ...snapshot.dailyLines.map((line) => [
        line.label,
        line.hint,
        formatSignedRupiah(line.amount),
      ]),
      [m.reports_daily_expected(), snapshot.todayLabel, formatRupiah(expected)],
    ],
  };
}

export function buildReconciliationExportTable(snapshot: ReconciliationSnapshot): ExportTable {
  const totals = computeReconciliationTotals(snapshot);
  return {
    header: [m.reports_group(), m.reports_item(), m.reports_amount()],
    rows: [
      [m.reconciliation_owed(), m.reconciliation_owed_savings(), formatRupiah(snapshot.savings)],
      [m.reconciliation_owed(), m.reconciliation_owed_payables(), formatRupiah(snapshot.payables)],
      [m.reconciliation_owed(), m.reconciliation_owed_suspense(), formatRupiah(snapshot.suspense)],
      [m.reconciliation_owed(), m.reconciliation_owed_total(), formatRupiah(totals.owed)],
      [m.reconciliation_held(), m.reconciliation_held_safe(), formatRupiah(snapshot.safeCounted)],
      [m.reconciliation_held(), m.reconciliation_held_bank(), formatRupiah(snapshot.bank)],
      [
        m.reconciliation_held(),
        m.reconciliation_held_staff_cash(),
        formatRupiah(snapshot.staffCash),
      ],
      [
        m.reconciliation_held(),
        m.reconciliation_held_staff_receivables(),
        formatRupiah(snapshot.staffReceivables),
      ],
      [m.reconciliation_held(), m.reconciliation_held_total(), formatRupiah(totals.held)],
      [
        m.reconciliation_difference(),
        totals.balanced ? m.reconciliation_balanced() : m.reconciliation_unbalanced(),
        formatSignedRupiah(totals.difference),
      ],
    ],
  };
}

export function buildWeeklyReportExportTable(snapshot: WeeklyReportSnapshot): ExportTable {
  return {
    header: [
      m.weekly_report_col_staff(),
      m.weekly_report_role(),
      m.weekly_report_col_reversals(),
      m.weekly_report_reversal_amount(),
      m.weekly_report_col_corrections(),
      m.weekly_report_col_mismatches(),
      m.weekly_report_col_late(),
      m.weekly_report_col_pin(),
    ],
    rows: sortWeeklyRows(snapshot.rows).map((r) => [
      r.staffName,
      r.role,
      r.reversals,
      formatRupiah(r.reversalAmount),
      r.corrections,
      r.mismatches,
      r.lateHandovers,
      r.pinFailures,
    ]),
  };
}

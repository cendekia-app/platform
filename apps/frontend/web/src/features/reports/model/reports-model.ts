import { formatRupiah } from "@cendekia/i18n";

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

/** Reconciliation invariant (spec 0014 FR-007): held (safe + bank) minus owed (savings + payables + suspense). */
export function computeReconciliationTotals(
  snapshot: ReconciliationSnapshot,
): ReconciliationTotals {
  const owed = snapshot.savings + snapshot.payables + snapshot.suspense;
  const held = snapshot.safeCounted + snapshot.bank;
  const difference = held - owed;
  return { owed, held, difference, balanced: difference === 0 };
}

export function countStaffSignals(row: WeeklyStaffRow): number {
  return row.reversals + row.corrections + row.mismatches + row.lateHandovers;
}

/** Spec 0014 UX-004: staff with any signal come first, most signals on top. */
export function sortWeeklyRows(rows: readonly WeeklyStaffRow[]): WeeklyStaffRow[] {
  return rows.toSorted((a, b) => countStaffSignals(b) - countStaffSignals(a));
}

export function buildDailyPreviewExportTable(snapshot: ReportsSnapshot): ExportTable {
  const expected = computeDailyExpected(snapshot.openingBalance, snapshot.dailyLines);
  return {
    header: ["Pos", "Keterangan", "Nominal"],
    rows: [
      ["Saldo awal brankas", snapshot.openingHint, formatRupiah(snapshot.openingBalance)],
      ...snapshot.dailyLines.map((line) => [
        line.label,
        line.hint,
        formatSignedRupiah(line.amount),
      ]),
      ["Seharusnya di brankas", snapshot.todayLabel, formatRupiah(expected)],
    ],
  };
}

export function buildReconciliationExportTable(snapshot: ReconciliationSnapshot): ExportTable {
  const totals = computeReconciliationTotals(snapshot);
  return {
    header: ["Kelompok", "Pos", "Nominal"],
    rows: [
      ["Kewajiban", "Tabungan murid", formatRupiah(snapshot.savings)],
      ["Kewajiban", "Terkumpul untuk keperluan", formatRupiah(snapshot.payables)],
      ["Kewajiban", "Belum jelas (suspense)", formatRupiah(snapshot.suspense)],
      ["Kewajiban", "Jumlah kewajiban", formatRupiah(totals.owed)],
      ["Dipegang", "Brankas, hasil hitung", formatRupiah(snapshot.safeCounted)],
      ["Dipegang", "Rekening bank", formatRupiah(snapshot.bank)],
      ["Dipegang", "Jumlah dipegang", formatRupiah(totals.held)],
      [
        "Selisih",
        totals.balanced ? "Seimbang" : "Ada selisih",
        formatSignedRupiah(totals.difference),
      ],
    ],
  };
}

export function buildWeeklyReportExportTable(snapshot: WeeklyReportSnapshot): ExportTable {
  return {
    header: [
      "Petugas",
      "Peran",
      "Pembatalan",
      "Nominal pembatalan",
      "Koreksi setoran",
      "Selisih amplop",
      "Serah terlambat",
    ],
    rows: sortWeeklyRows(snapshot.rows).map((r) => [
      r.staffName,
      r.role,
      r.reversals,
      formatRupiah(r.reversalAmount),
      r.corrections,
      r.mismatches,
      r.lateHandovers,
    ]),
  };
}

import { describe, expect, it } from "vitest";

import {
  buildDailyPreviewExportTable,
  buildReconciliationExportTable,
  buildWeeklyReportExportTable,
  computeDailyExpected,
  computeNetGradeFlow,
  computeParticipationPercent,
  computeReconciliationTotals,
  countStaffSignals,
  sortWeeklyRows,
} from "./reports-model";
import type {
  ReconciliationSnapshot,
  ReportsSnapshot,
  WeeklyReportSnapshot,
} from "./reports-repository";

const RECONCILIATION: ReconciliationSnapshot = {
  asOf: "Jumat, 6 November 2026",
  lockedBy: "Sri Rahayu",
  lockedAt: "14.55",
  savings: 148_250_000,
  payables: 18_400_000,
  suspense: 0,
  safeCounted: 3_860_000,
  bank: 162_790_000,
  dormantAccounts: [],
};

const WEEKLY: WeeklyReportSnapshot = {
  period: "2–6 November 2026",
  generatedAt: "Senin, 9 Nov 05.00",
  rows: [
    {
      id: "s-1",
      staffName: "Dewi Kartika",
      role: "Wali Kelas 5A",
      reversals: 0,
      reversalAmount: 0,
      corrections: 0,
      mismatches: 0,
      lateHandovers: 0,
    },
    {
      id: "s-2",
      staffName: "Budi Santoso",
      role: "Wali Kelas 5B",
      reversals: 1,
      reversalAmount: 50_000,
      corrections: 1,
      mismatches: 1,
      lateHandovers: 0,
    },
    {
      id: "s-3",
      staffName: "Andi Pratama",
      role: "Teller",
      reversals: 0,
      reversalAmount: 0,
      corrections: 1,
      mismatches: 0,
      lateHandovers: 0,
    },
  ],
};

describe("reports model", () => {
  it("computes daily expected balance and net grade flow in integer rupiah", () => {
    const expected = computeDailyExpected(2_450_000, [
      { key: "dep", label: "Setoran masuk", hint: "", amount: 3_760_000 },
      { key: "wd", label: "Penarikan", hint: "", amount: -850_000 },
      { key: "bank", label: "Setor ke bank", hint: "", amount: -1_500_000 },
    ]);
    expect(expected).toBe(3_860_000);
    expect(
      computeNetGradeFlow([
        { grade: "Kelas 1", deposits: 2_100_000, spend: 400_000 },
        { grade: "Kelas 2", deposits: 1_900_000, spend: 300_000 },
      ]),
    ).toBe(3_300_000);
    expect(computeParticipationPercent(455, 641)).toBe(71);
    expect(computeParticipationPercent(0, 0)).toBe(0);
  });

  it("computes balanced and mismatched reconciliation totals", () => {
    const balanced = computeReconciliationTotals(RECONCILIATION);
    expect(balanced).toEqual({
      owed: 166_650_000,
      held: 166_650_000,
      difference: 0,
      balanced: true,
    });

    const mismatched = computeReconciliationTotals({
      ...RECONCILIATION,
      safeCounted: 3_810_000,
    });
    expect(mismatched.difference).toBe(-50_000);
    expect(mismatched.balanced).toBe(false);
  });

  it("sorts weekly staff rows by signal count descending", () => {
    const sorted = sortWeeklyRows(WEEKLY.rows);
    expect(sorted.map((r) => r.id)).toEqual(["s-2", "s-3", "s-1"]);
    expect(countStaffSignals(sorted[0]!)).toBe(3);
    expect(countStaffSignals(sorted[2]!)).toBe(0);
  });

  it("builds export tables for daily preview, reconciliation, and weekly report", () => {
    const snapshot: ReportsSnapshot = {
      unitLabel: "SD Islam Cendekia",
      updatedTime: "13.40",
      todayLabel: "Senin, 9 November 2026",
      dailyClosed: false,
      openingBalance: 2_450_000,
      openingHint: "Hasil tutup kas Jumat 6 Nov",
      dailyLines: [{ key: "dep", label: "Setoran masuk", hint: "Meja bendahara", amount: 500_000 }],
      gradeFlows: [],
      items: [],
      summaries: {
        week: {
          deposits: 0,
          depositsFoot: "",
          withdrawals: 0,
          withdrawalsFoot: "",
          activeStudents: 0,
          totalStudents: 0,
        },
        month: {
          deposits: 0,
          depositsFoot: "",
          withdrawals: 0,
          withdrawalsFoot: "",
          activeStudents: 0,
          totalStudents: 0,
        },
      },
    };
    expect(buildDailyPreviewExportTable(snapshot).header).toEqual(["Pos", "Keterangan", "Nominal"]);
    expect(buildReconciliationExportTable(RECONCILIATION).rows).toHaveLength(8);
    expect(buildWeeklyReportExportTable(WEEKLY).rows[0]?.[0]).toBe("Budi Santoso");
  });
});

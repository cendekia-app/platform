import type { LedgerReconciliation } from "@cendekia/api-client/finance";

export interface LedgerRepository {
  latest(unit: string, signal: AbortSignal): Promise<LedgerReconciliation>;
}

export type ReportPeriod = "week" | "month";

export interface ReportCatalogItem {
  readonly id: "daily" | "class" | "balance" | "costs";
  readonly title: string;
  readonly description: string;
  readonly period: string;
  readonly updatedAt: string;
}

export interface DailyCashLine {
  readonly key: string;
  readonly label: string;
  readonly hint: string;
  /** Signed integer rupiah: positive for inflows, negative for outflows. */
  readonly amount: number;
}

export interface GradeCashFlow {
  readonly grade: string;
  readonly deposits: number;
  readonly spend: number;
}

export interface PeriodSummary {
  readonly deposits: number;
  readonly depositsFoot: string;
  readonly withdrawals: number;
  readonly withdrawalsFoot: string;
  readonly activeStudents: number;
  readonly totalStudents: number;
}

export interface ReportsSnapshot {
  readonly updatedTime: string;
  readonly todayLabel: string;
  readonly dailyClosed: boolean;
  readonly openingBalance: number;
  readonly openingHint: string;
  readonly dailyLines: readonly DailyCashLine[];
  readonly gradeFlows: readonly GradeCashFlow[];
  readonly items: readonly ReportCatalogItem[];
  readonly summaries: Record<ReportPeriod, PeriodSummary>;
}

export interface DormantAccountRow {
  readonly id: string;
  readonly studentName: string;
  readonly classCode: string;
  readonly lastActivity: string;
  readonly balance: number;
}

export interface ReconciliationSnapshot {
  readonly asOf: string;
  readonly lockedBy: string;
  readonly lockedAt: string;
  readonly savings: number;
  readonly payables: number;
  readonly suspense: number;
  readonly safeCounted: number;
  readonly bank: number;
  readonly staffCash: number;
  readonly staffReceivables: number;
  readonly dormantAccounts: readonly DormantAccountRow[];
}

export interface WeeklyStaffRow {
  readonly id: string;
  readonly staffName: string;
  readonly role: string;
  readonly reversals: number;
  readonly reversalAmount: number;
  readonly corrections: number;
  readonly mismatches: number;
  readonly lateHandovers: number;
  readonly pinFailures: number;
}

export interface WeeklyReportSnapshot {
  readonly period: string;
  readonly generatedAt: string;
  readonly rows: readonly WeeklyStaffRow[];
}

export interface ReportsRepository {
  readReports(unitId: string): Promise<ReportsSnapshot | null>;
  readReconciliation(unitId: string): Promise<ReconciliationSnapshot | null>;
  readWeeklyReport(unitId: string): Promise<WeeklyReportSnapshot | null>;
}

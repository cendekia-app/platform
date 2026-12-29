import type { PagePath } from "~/lib/page-path";

import type { Period } from "./period";

/** What a dashboard block depends on: a module key, and optionally one part of it sold on its own. */
export type BlockModule = { module: string; part?: string };

/** A figure against the period before, in percentage points or percent; null when there is nothing to compare. */
type Change = number | null;

/** One decision waiting for the principal, from the module that asks for it. */
type QueueItem = BlockModule & {
  id: string;
  time: string;
  title: string;
  /** Who passed it on. */
  meta: string;
  route: PagePath;
  count: number;
};

/** One event in the school's week. */
type AgendaItem = {
  id: string;
  /** ISO date and local time ("08.00"). */
  date: string;
  time: string;
  title: string;
  status: string;
  place: string;
};

export type SchoolAttendance = {
  today: { present: number; total: number; sick: number; permit: number; absent: number };
  /** The range's attendance change in percentage points; it does not describe today's snapshot. */
  trendChange: Change;
  /** The period the series covers; null for an undated demo snapshot. */
  period: Period | null;
  /** Per day of the period. Null when the requested trend cannot be produced. */
  daily: { label: string; value: number; prior: number | null }[] | null;
  /** This month's rate per rombel, by tingkat. */
  byClass: { grade: string; rombels: { mark: string; value: number }[] }[];
};

/**
 * One unit's whole-school picture for the principal's Ringkasan (prototype "PrincipalDashboard"): every block names
 * the module its figures come from, so a school that has not bought it does not see it.
 */
export type SchoolOverview = {
  /** Month the money figures cover, ISO "YYYY-MM". */
  month: string;
  /** Null when the unit has no attendance entitlement; it is not an available zero. */
  attendance: SchoolAttendance | null;
  billing: { billed: number; paid: number; overdue60: number; paidCount: number; change: Change };
  reportCards: { ready: number; classes: number; publish: string };
  staff: { present: number; total: number; leave: number; duty: number };
  admissions: {
    applicants: number;
    quota: number;
    verified: number;
    closes: string;
    change: Change;
  };
  savings: { balance: number; participation: number; difference: number; change: Change };
  bos: { ceiling: number; spent: number };
  /** Average final grade per tingkat this semester. */
  grades: { label: string; value: number }[];
  queue: QueueItem[];
  agenda: AgendaItem[];
};

/** One institution of the foundation, side by side with the others. */
export type InstitutionPulse = {
  id: string;
  name: string;
  /** Jenjang as the foundation names it ("SD", "SMP"). */
  level: string;
  students: number;
  staff: number;
  /** Null means the institution does not have the corresponding module or part. */
  balance: number | null;
  attendance: number | null;
  billingPaid: number | null;
  overdue60: number | null;
  reportCards: { ready: number; classes: number } | null;
  /** Time the day's cash was closed, or null while it is still open. */
  closedAt: string | null;
};

/** The academic term named by a report-card readiness snapshot, not its query or comparison period. */
export type ReportCardTerm = { schoolYear: string; semester: 1 | 2 };

/** The foundation's Ringkasan (prototype "FoundationDashboard"): every institution on the same few measures. */
export type FoundationOverview = {
  /** Jakarta civil date of the source snapshot, ISO "YYYY-MM-DD"; null when its date is unknown. */
  snapshotOn: string | null;
  /** Month the billing snapshot covers, ISO "YYYY-MM". */
  month: string;
  /** The shared term of the available report-card counts, if the source identifies it. */
  reportCardTerm: ReportCardTerm | null;
  institutions: InstitutionPulse[];
  balanceChange: Change;
  billingChange: Change;
  studentsChange: Change;
  /** Time by which every institution closes its day. */
  closeBy: string;
  /** Demo balance illustration keyed by institution; its newest column is the snapshot, not a closed month. */
  monthly: ({ label: string } & Record<string, number | string>)[];
  certifiedTeachers: { certified: number; total: number };
};

/**
 * Dashboard repository port (Spec 0031 BR-003). A read resolves to null when its source has no figures.
 * The demo adapter serves synthetic data. The API adapter returns null until dashboard endpoints are available.
 */
export interface DashboardRepository {
  /** The unit's overview; `unitId` null reads the active unit. */
  getSchoolOverview(unitId: string | null, period: Period): Promise<SchoolOverview | null>;
  /** Dated snapshot only; there is no foundation attendance range read or comparison yet. */
  getFoundationOverview(): Promise<FoundationOverview | null>;
}

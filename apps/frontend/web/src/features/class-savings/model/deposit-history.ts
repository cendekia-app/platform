import { isRupiah } from "@cendekia/core/finance";

import type { WriteHeaders } from "~/components/desk/desk-request";

export type DepositEntry = {
  id: string;
  /** Local day the deposit was recorded, YYYY-MM-DD; null when the server leaves it out. */
  day: string | null;
  channel: "collective" | "teller" | null;
  className: string | null;
  savers: number;
  /** Whole rupiah as recorded. */
  total: number;
  /** Whole rupiah the deposit is worth now, after its corrections. */
  standing: number;
  /** Lines a correction replaced or voided. */
  corrected: number;
};

export type LineStatus = "pending" | "credited" | "voided" | "corrected";

export type DepositLine = {
  id: string;
  receiptNumber: string;
  student: string | null;
  /** Whole rupiah on the receipt. */
  amount: number;
  /** Whole rupiah a corrected line is worth now. */
  corrected?: number;
  status: LineStatus;
};

export type CorrectionStatus = "pending" | "approved" | "rejected" | "cancelled";

export type Correction = {
  id: string;
  student: string | null;
  className: string | null;
  receiptNumber: string | null;
  /** Whole rupiah on the receipt. */
  before: number;
  /** Whole rupiah it should have been; null cancels the deposit. */
  after: number | null;
  reason: string;
  status: CorrectionStatus;
  requester: string | null;
  requestedByViewer: boolean | null;
  requestedAt: string;
  decidedAt: string | null;
  decisionReason: string | null;
  version: number;
};

type NewCorrection = { depositLineId: string; reason: string; correctedAmount?: number };

type HistoryPage<T> = { items: T[]; nextCursor?: string };

export interface DepositHistoryRepository {
  /** Deposits the person may read, the newest first; one class when group is given. */
  deposits(unit: string, group: string | null, cursor?: string): Promise<HistoryPage<DepositEntry>>;
  lines(unit: string, deposit: DepositEntry): Promise<DepositLine[]>;
  /** Opens the printable receipts of one deposit. */
  print(deposit: DepositEntry): Promise<void>;
  corrections(unit: string, cursor?: string): Promise<HistoryPage<Correction>>;
  correct(input: NewCorrection, headers: WriteHeaders): Promise<Correction>;
  cancelCorrection(id: string, headers: WriteHeaders): Promise<Correction>;
}

export const reasonLength = { min: 10, max: 500 } as const;
/** The most one deposit line may hold (spec 0001 CreateDepositCorrectionRequest). */
export const maxLine = 100_000_000;

/** A line already voided or corrected keeps its history and takes no second correction (FR-020). */
export const canCorrect = (line: DepositLine) =>
  line.status === "pending" || line.status === "credited";

type Worth = Pick<DepositLine, "amount" | "corrected" | "status">;

/**
 * What a line is worth now. A line corrected after the count keeps its place with the new amount (FR-027); one voided
 * before the count is worth nothing, since its replacement is a deposit of its own (FR-026).
 */
export function worthOf(line: Worth): number {
  if (line.status === "voided") return 0;
  return line.status === "corrected" ? (line.corrected ?? 0) : line.amount;
}

export function standingOf(lines: readonly Worth[]) {
  return {
    standing: lines.reduce((sum, line) => sum + worthOf(line), 0),
    corrected: lines.filter(({ status }) => status === "voided" || status === "corrected").length,
  };
}

export type CorrectionDraft = {
  kind: "amount" | "cancel";
  amount: number;
  reason: string;
};
export type CorrectionField = "amount" | "reason";

/** The first thing to fix before a correction can go to the principal (FR-018). */
export function correctionProblem(
  draft: CorrectionDraft,
  before: number,
): { field: CorrectionField; code: "missing" | "same" | "exceeds" | "short" } | null {
  if (draft.kind === "amount") {
    if (!isRupiah(draft.amount) || draft.amount <= 0) return { field: "amount", code: "missing" };
    if (draft.amount > maxLine) return { field: "amount", code: "exceeds" };
    if (draft.amount === before) return { field: "amount", code: "same" };
  }
  if (draft.reason.trim().length < reasonLength.min) return { field: "reason", code: "short" };
  return null;
}

import { isRupiah } from "@cendekia/core/finance";

import type { DeskPort, WriteHeaders } from "~/components/desk/desk-request";

export type DeductionPurpose = {
  id: string;
  name: string;
  /** Whole rupiah per student; null when there is no cap. */
  maxAmount: number | null;
};

export type DeductionAccount = {
  accountId: string;
  studentId: string;
  name: string;
  classId: string | null;
  className: string | null;
  /** Whole rupiah integer. */
  balance: number;
  status: "active" | "frozen" | "closed";
};

export type DeductionTerms = {
  /** The school's own cap per student, whole rupiah; null when there is none. */
  maxAmount: number | null;
};

export type SkipReason = "no_account" | "account_frozen" | "account_closed";

export type SkippedStudent = { name: string | null; reason: SkipReason };

export type DeductionBatch = {
  count: number;
  total: number;
  skipped: SkippedStudent[];
};

export type ClassMember = { studentId: string; name: string };

export type CreateDeductionsInput = {
  purposeId: string;
  /** Whole rupiah per student. */
  amount: number;
} & ({ classGroupId: string } | { accountIds: string[] });

export interface DeductionRepository extends DeskPort {
  terms(unit: string): Promise<DeductionTerms>;
  /** Active purposes only, the most used first (spec 0013 UX-001). */
  purposes(unit: string): Promise<DeductionPurpose[]>;
  /** Every savings account, so a class shows who will be skipped and why. */
  accounts(unit: string): Promise<DeductionAccount[]>;
  /** Everyone in the class today, also those without an account. */
  members(unit: string, classId: string): Promise<ClassMember[]>;
  create(input: CreateDeductionsInput, headers: WriteHeaders): Promise<DeductionBatch>;
}

/** One request covers at most this many students (spec 0013 CreateDeductionsRequest). */
export const maxStudents = 60;

/** No school may ask for more per student, whole rupiah (spec 0013 BR-009). */
export const maxAmount = 100_000_000;

export type DeductionPreview = {
  charged: DeductionAccount[];
  skipped: SkippedStudent[];
  /** Charged students whose balance is below the amount today; their guardian cannot approve until it is topped up. */
  short: DeductionAccount[];
  total: number;
};

/** Who a request will charge, before it is sent (UX-004). */
export function previewDeductions(
  accounts: readonly DeductionAccount[],
  amount: number,
  members: readonly ClassMember[] = [],
): DeductionPreview {
  const charged = accounts.filter((item) => item.status === "active");
  const holders = new Set(accounts.map((item) => item.studentId));
  return {
    charged,
    skipped: [
      ...accounts.flatMap(({ name, status }) =>
        status === "active" ? [] : [{ name, reason: `account_${status}` as const }],
      ),
      ...members.flatMap(({ studentId, name }) =>
        holders.has(studentId) ? [] : [{ name, reason: "no_account" as const }],
      ),
    ],
    short: charged.filter((item) => item.balance < amount),
    total: charged.length * amount,
  };
}

/** The tightest of the purpose's cap, the school's and the fixed one. */
export function amountCap(
  purpose: DeductionPurpose | undefined,
  terms: DeductionTerms | undefined,
) {
  return Math.min(purpose?.maxAmount ?? maxAmount, terms?.maxAmount ?? maxAmount);
}

export type DeductionField = "purpose" | "target" | "amount";
export type DeductionProblem = {
  field: DeductionField;
  code: "missing" | "exceeds" | "nobody" | "too_many";
};

export function deductionProblem(draft: {
  purpose: DeductionPurpose | undefined;
  chosen: boolean;
  charged: number;
  /** Charged and skipped together: the server counts the whole class. */
  asked: number;
  amount: number;
  cap: number;
}): DeductionProblem | null {
  if (!draft.purpose) return { field: "purpose", code: "missing" };
  if (!draft.chosen) return { field: "target", code: "missing" };
  if (draft.charged === 0) return { field: "target", code: "nobody" };
  if (draft.asked > maxStudents) return { field: "target", code: "too_many" };
  if (!isRupiah(draft.amount) || draft.amount <= 0) return { field: "amount", code: "missing" };
  if (draft.amount > draft.cap) return { field: "amount", code: "exceeds" };
  return null;
}

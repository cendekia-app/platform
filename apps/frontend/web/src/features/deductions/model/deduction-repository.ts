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

export type DeductionBatch = {
  count: number;
  total: number;
  skipped: { name: string | null; reason: SkipReason }[];
};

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
  create(input: CreateDeductionsInput, headers: WriteHeaders): Promise<DeductionBatch>;
}

/** One request covers at most this many students (spec 0013 CreateDeductionsRequest). */
export const maxStudents = 60;

export type DeductionPreview = {
  charged: DeductionAccount[];
  skipped: DeductionAccount[];
  /** Charged students whose balance is below the amount today; their guardian cannot approve until it is topped up. */
  short: DeductionAccount[];
  total: number;
};

/** Who a request will charge, before it is sent (UX-004). */
export function previewDeductions(
  accounts: readonly DeductionAccount[],
  amount: number,
): DeductionPreview {
  const charged = accounts.filter((item) => item.status === "active");
  return {
    charged,
    skipped: accounts.filter((item) => item.status !== "active"),
    short: charged.filter((item) => item.balance < amount),
    total: charged.length * amount,
  };
}

/** The tighter of the purpose's cap and the school's; null when neither is set. */
export function amountCap(
  purpose: DeductionPurpose | undefined,
  terms: DeductionTerms | undefined,
) {
  const caps = [purpose?.maxAmount, terms?.maxAmount].filter((cap) => cap != null);
  return caps.length ? Math.min(...caps) : null;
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
  amount: number;
  cap: number | null;
}): DeductionProblem | null {
  if (!draft.purpose) return { field: "purpose", code: "missing" };
  if (!draft.chosen) return { field: "target", code: "missing" };
  if (draft.charged === 0) return { field: "target", code: "nobody" };
  if (draft.charged > maxStudents) return { field: "target", code: "too_many" };
  if (!Number.isSafeInteger(draft.amount) || draft.amount <= 0)
    return { field: "amount", code: "missing" };
  if (draft.cap !== null && draft.amount > draft.cap) return { field: "amount", code: "exceeds" };
  return null;
}

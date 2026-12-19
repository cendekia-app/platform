export type DeductionStatus = "pending" | "approved" | "declined" | "expired" | "cancelled";

export type DeductionPurposeOption = {
  id: string;
  name: string;
  /** Optional whole rupiah integer limit per student. */
  max?: number;
  uses: number;
};

export type ClassStudent = {
  nis: string;
  name: string;
  classCode: string;
  guardian: string;
  /** Whole rupiah integer balance. */
  balance: number;
  /** Present when the student cannot be charged (frozen account, transferred, etc.). */
  skipReason?: "frozen" | "transferred";
};

export type DeductionRequest = {
  id: string;
  nis: string;
  cancelReason?: string;
  student: string;
  classCode: string;
  guardian: string;
  /** Whole rupiah integer. */
  amount: number;
  /** Whole rupiah integer before deduction. */
  balance: number;
  purpose: string;
  requester: string;
  at: string;
  expires: string;
  status: DeductionStatus;
};

export type CreateDeductionBatchInput = {
  purposeId: string;
  target: "class" | "student";
  nis?: string;
  /** Whole rupiah integer per student. */
  amount: number;
  requester: string;
};

export type Decision = "approve" | "decline";
export type DeductionPinResult =
  | { ok: true; rows: DeductionRequest[] }
  | { ok: false; reason: "pin" | "insufficient"; attemptsLeft: number; locked: boolean };

export type DeductionAmountError = "empty" | "non_integer" | "exceeds_max";

export interface DeductionRepository {
  maxPinAttempts: number;
  demoPinHint?: string;
  list(): DeductionRequest[];
  activePurposes(): DeductionPurposeOption[];
  students(): ClassStudent[];
  createBatch(input: CreateDeductionBatchInput): {
    created: DeductionRequest[];
    rows: DeductionRequest[];
  };
  cancel(id: string, reason: string): DeductionRequest[];
  restore(id: string): DeductionRequest[];
  verifyPin(id: string, pin: string, decision: Decision): DeductionPinResult;
  attemptsLeft(id: string): number;
}

export function validateDeductionAmount(
  amount: number,
  purposeMax: number | undefined,
): DeductionAmountError | null {
  if (!Number.isSafeInteger(amount)) return "non_integer";
  if (amount <= 0) return "empty";
  if (purposeMax !== undefined && amount > purposeMax) return "exceeds_max";
  return null;
}

export function previewDeductionBatch(
  students: ClassStudent[],
  target: "class" | "student",
  nis: string | undefined,
  amount: number,
): {
  charged: ClassStudent[];
  skipped: (ClassStudent & { skipReason: string })[];
  total: number | null;
} {
  const pool = target === "class" ? students : students.filter((student) => student.nis === nis);
  const charged = pool.filter((student) => !student.skipReason);
  const skipped = pool.filter((student): student is ClassStudent & { skipReason: string } =>
    Boolean(student.skipReason),
  );
  const safeAmount = Number.isSafeInteger(amount) && amount > 0 ? amount : 0;
  const total = charged.length * safeAmount;
  return {
    charged,
    skipped,
    total: Number.isSafeInteger(total) ? total : null,
  };
}

/** Maker-checker rule (spec 0013 BR-001): requester cannot run guardian PIN at the desk. */
export function canApproveDeductionAtDesk(
  request: Pick<DeductionRequest, "status" | "requester">,
  viewerName: string | null,
  canApprove: boolean,
): boolean {
  return request.status === "pending" && canApprove && viewerName !== request.requester;
}

export type WithdrawalStatus = "pending" | "approved" | "declined" | "expired" | "cancelled";

export type StudentAccount = {
  accountId: string;
  studentId: string;
  name: string;
  /** Class name; null when the roster does not say. */
  className: string | null;
  /** Whole rupiah integer. */
  balance: number;
};

export type CashSource = { id: string; label: string; kind: "safe" | "staff" };

export type Guardian = {
  id: string;
  name: string;
  /** False when this role cannot see the authority status; the server decides when the PIN is sent. */
  authorityKnown: boolean;
};

export type WithdrawalRequest = {
  id: string;
  studentId: string;
  accountId: string;
  student: string;
  className: string | null;
  /** Whole rupiah integer. */
  amount: number;
  /** The student's balance now, whole rupiah; null when it could not be read. */
  balance: number | null;
  sourceLabel: string | null;
  requester: string | null;
  /** The signed-in person recorded it, so someone else runs the desk step (BR-001); null when unchecked. */
  requestedByViewer: boolean | null;
  requestedAt: string;
  expiresAt: string;
  status: WithdrawalStatus;
  receiptNumber: string | null;
  note: string | null;
  cancelReason: string | null;
  version: number;
};

export type WithdrawalPage = { items: WithdrawalRequest[]; nextCursor?: string | undefined };

export type WithdrawalTerms = {
  enabled: boolean;
  /** Whole rupiah per withdrawal; null when the school sets no limit. */
  maxPerTransaction: number | null;
};

export type CreateWithdrawalInput = {
  accountId: string;
  /** Whole rupiah integer. */
  amount: number;
  paidFromAccountId: string;
  note?: string;
};

export type DeskDecision = { approve: boolean; guardianId: string; pin: string };

/** Sent with every write; the hooks keep them unchanged across a retry. */
export type WriteHeaders = Record<string, string>;

export interface WithdrawalRepository {
  /** Only the demo adapter sets this, so a walkthrough knows the synthetic PIN. */
  demoPinHint?: string;
  terms(unit: string): Promise<WithdrawalTerms>;
  list(unit: string, cursor?: string): Promise<WithdrawalPage>;
  get(unit: string, id: string): Promise<WithdrawalRequest>;
  students(unit: string): Promise<StudentAccount[]>;
  cashSources(unit: string): Promise<CashSource[]>;
  /** Current guardians of the student, without those known to lack verified authority. */
  guardians(unit: string, studentId: string): Promise<Guardian[]>;
  create(input: CreateWithdrawalInput, headers: WriteHeaders): Promise<WithdrawalRequest>;
  cancel(id: string, reason: string, headers: WriteHeaders): Promise<WithdrawalRequest>;
  /** The PIN goes straight to the request and is never kept. */
  decide(id: string, decision: DeskDecision, headers: WriteHeaders): Promise<WithdrawalRequest>;
  receipt(unit: string, id: string): Promise<Blob>;
}

export type WithdrawalAmountError = "empty" | "non_integer" | "exceeds_max" | "exceeds_balance";

export function validateWithdrawalAmount(
  amount: number,
  balance: number,
  maxPerTransaction: number | null | undefined,
): WithdrawalAmountError | null {
  if (!Number.isSafeInteger(amount)) return "non_integer";
  if (amount <= 0) return "empty";
  if (maxPerTransaction != null && amount > maxPerTransaction) return "exceeds_max";
  if (amount > balance) return "exceeds_balance";
  return null;
}

/** Maker-checker (spec 0013 BR-001): the person who recorded a withdrawal cannot run its desk step. */
export function canVerifyAtDesk(
  request: Pick<WithdrawalRequest, "status" | "requestedByViewer">,
  canApprove: boolean,
): boolean {
  return request.status === "pending" && canApprove && request.requestedByViewer === false;
}

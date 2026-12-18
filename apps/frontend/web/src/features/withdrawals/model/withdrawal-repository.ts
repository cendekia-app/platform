export type WithdrawalStatus = "pending" | "approved" | "declined" | "expired" | "cancelled";

/** Withdrawals pay out of the treasurer's safe or a teller's drawer (spec 0013 FR-017). */
export type CashSource = "safe" | "drawer";

export type StudentAccount = {
  nis: string;
  name: string;
  classCode: string;
  guardian: string;
  /** Whole rupiah integer. */
  balance: number;
};

export type WithdrawalRequest = {
  id: string;
  student: string;
  classCode: string;
  guardian: string;
  /** Whole rupiah integer. */
  amount: number;
  /** Whole rupiah integer before this withdrawal. */
  balance: number;
  from: CashSource;
  requester: string;
  at: string;
  expires: string;
  status: WithdrawalStatus;
  evidenceCount?: number;
};

export type CreateWithdrawalInput = {
  nis: string;
  /** Whole rupiah integer. */
  amount: number;
  from: CashSource;
  requester: string;
  evidenceCount?: number;
};

export type PinVerificationResult =
  | { ok: true; rows: WithdrawalRequest[] }
  | { ok: false; attemptsLeft: number; locked: boolean };

export type WithdrawalAmountError = "empty" | "non_integer" | "exceeds_max" | "exceeds_balance";

export interface WithdrawalRepository {
  /** Whole rupiah integer limit per transaction (policy `finance.withdrawal_max_amount`). */
  maxPerTransaction: number;
  maxPinAttempts: number;
  /** Only populated by the synthetic demo adapter. */
  demoPinHint?: string;
  list(): WithdrawalRequest[];
  students(): StudentAccount[];
  create(input: CreateWithdrawalInput): WithdrawalRequest;
  cancel(id: string): WithdrawalRequest[];
  restore(id: string): WithdrawalRequest[];
  verifyPin(id: string, pin: string): PinVerificationResult;
  decline(id: string): WithdrawalRequest[];
}

export function validateWithdrawalAmount(
  amount: number,
  balance: number,
  maxPerTransaction: number,
): WithdrawalAmountError | null {
  if (!Number.isSafeInteger(amount)) return "non_integer";
  if (amount <= 0) return "empty";
  if (amount > maxPerTransaction) return "exceeds_max";
  if (amount > balance) return "exceeds_balance";
  return null;
}

export function remainingTransactionLimit(amount: number, maxPerTransaction: number): number {
  if (!Number.isSafeInteger(amount) || amount <= 0) return maxPerTransaction;
  return Math.max(0, maxPerTransaction - amount);
}

export function balanceAfterWithdrawal(
  request: Pick<WithdrawalRequest, "balance" | "amount">,
): number {
  return request.balance - request.amount;
}

/**
 * Maker-checker rule (spec 0013 BR-001): the person who recorded a withdrawal cannot run the desk
 * PIN step for it.
 */
export function canVerifyAtDesk(
  request: Pick<WithdrawalRequest, "status" | "requester">,
  viewerName: string | null,
  canApprove: boolean,
): boolean {
  return request.status === "pending" && canApprove && viewerName !== request.requester;
}

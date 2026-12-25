import type { DeskPort, DeskRequest, WriteHeaders } from "~/components/desk/desk-request";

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

export interface WithdrawalRepository extends DeskPort {
  terms(unit: string): Promise<WithdrawalTerms>;
  students(unit: string): Promise<StudentAccount[]>;
  cashSources(unit: string): Promise<CashSource[]>;
  create(input: CreateWithdrawalInput, headers: WriteHeaders): Promise<DeskRequest>;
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

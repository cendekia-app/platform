export type PaymentStatus = "pending" | "paid" | "rejected";
export type PaymentSource = "bank" | "safe";

export type PayablePurpose = {
  id: string;
  name: string;
  /** Whole rupiah currently held for this purpose and payable to a recipient. */
  payable: number;
};

export type PurposePayment = {
  id: string;
  purpose: string;
  /** Whole rupiah. */
  amount: number;
  /** Whole rupiah available when the payment was recorded. */
  payable: number;
  from: PaymentSource;
  recipient: string;
  reference: string;
  recorder: string;
  at: string;
  status: PaymentStatus;
  reason?: string;
};

export type NewPurposePayment = {
  purposeId: string;
  amount: number;
  from: PaymentSource;
  recipient: string;
  reference: string;
  recorder: string;
};

export type PurposePaymentRepository = {
  listPayments: () => PurposePayment[];
  listPayablePurposes: () => PayablePurpose[];
  recordPayment: (input: NewPurposePayment) => PurposePayment;
};

export type PaymentAmountError = "empty" | "non_integer" | "exceeds_payable";

/** Validates a purpose payment amount in whole rupiah against the payable balance. */
export function validatePaymentAmount(amount: number, payable: number): PaymentAmountError | null {
  if (!Number.isFinite(amount) || !Number.isInteger(amount)) return "non_integer";
  if (amount <= 0) return "empty";
  if (amount > payable) return "exceeds_payable";
  return null;
}

/** Formats the next BK-nnnn code after the highest existing code in the list. */
export function nextPaymentCode(payments: readonly PurposePayment[]): string {
  const highest = payments.reduce((max, payment) => {
    const match = /^BK-(\d+)$/.exec(payment.id);
    if (!match) return max;
    return Math.max(max, Number(match[1]));
  }, 44);
  return `BK-${String(highest + 1).padStart(4, "0")}`;
}

/** Extracts a concise school name (e.g. "SD Bina Bangsa" -> "Bina Bangsa") for synthetic recipients. */
export function shortUnitName(unitName?: string | null): string {
  const trimmed = unitName?.trim();
  if (!trimmed) return "Bina Bangsa";
  const stripped = trimmed.replace(/^(TK|KB|PAUD|SD|MI|SMP|MTs|SMA|MA|SMK)\s+/i, "").trim();
  return stripped || trimmed;
}

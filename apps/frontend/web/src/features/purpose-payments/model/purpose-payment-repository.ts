import { isRupiah } from "@cendekia/core/finance";

import type { WriteHeaders } from "~/components/desk/desk-request";

export type PaymentStatus = "pending" | "paid" | "rejected";

/** Money collected for a purpose going to whoever it was collected for (spec 0013 FR-021 to FR-023). */
export type PurposePayment = {
  id: string;
  purposeId: string;
  purpose: string;
  /** Whole rupiah. */
  amount: number;
  sourceLabel: string | null;
  recipient: string;
  reference: string;
  requester: string | null;
  requestedAt: string;
  status: PaymentStatus;
  rejection: string | null;
};

export type PayablePurpose = {
  id: string;
  name: string;
  /** Whole rupiah collected and not yet paid out. */
  held: number;
};

export type PaymentSource = { id: string; label: string };

export type NewPurposePayment = {
  purposeId: string;
  amount: number;
  paidFromAccountId: string;
  recipient: string;
  reference: string;
};

export interface PurposePaymentRepository {
  list(unit: string): Promise<PurposePayment[]>;
  /** Purposes that hold money, the fullest first. */
  payable(unit: string): Promise<PayablePurpose[]>;
  /** The safe and the bank accounts of the unit. */
  sources(unit: string): Promise<PaymentSource[]>;
  create(input: NewPurposePayment, headers: WriteHeaders): Promise<void>;
}

export type PaymentDraft = {
  purpose: PayablePurpose | undefined;
  amount: number;
  sourceId: string;
  recipient: string;
  reference: string;
};
export type PaymentField = "purpose" | "amount" | "source" | "recipient" | "reference";

/** The first thing to fix before a payment can go to the principal. */
export function paymentProblem(
  draft: PaymentDraft,
): { field: PaymentField; code: "missing" | "exceeds" | "short" } | null {
  if (!draft.purpose) return { field: "purpose", code: "missing" };
  if (!isRupiah(draft.amount) || draft.amount <= 0) return { field: "amount", code: "missing" };
  if (draft.amount > draft.purpose.held) return { field: "amount", code: "exceeds" };
  if (!draft.sourceId) return { field: "source", code: "missing" };
  if (draft.recipient.trim().length < 3) return { field: "recipient", code: "short" };
  if (!draft.reference.trim()) return { field: "reference", code: "missing" };
  return null;
}

/** Whole rupiah already asked for from a purpose and still waiting for the principal. */
export const waitingFor = (payments: readonly PurposePayment[], purposeId: string) =>
  payments
    .filter((item) => item.purposeId === purposeId && item.status === "pending")
    .reduce((sum, item) => sum + item.amount, 0);

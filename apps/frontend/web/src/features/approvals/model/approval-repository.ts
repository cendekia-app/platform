import type { WriteHeaders } from "~/components/desk/desk-request";

export type ApprovalKind = "payment" | "purpose" | "correction";

type Common = {
  id: string;
  requester: string | null;
  /** The signed-in person asked for it, so someone else decides (spec 0013 BR-001); null when unchecked. */
  requestedByViewer: boolean | null;
  requestedAt: string;
  version: number;
};

export type PaymentApproval = Common & {
  kind: "payment";
  purpose: string;
  /** Whole rupiah. */
  amount: number;
  /** Whole rupiah the purpose holds now; null when it could not be read. */
  held: number | null;
  sourceLabel: string | null;
  recipient: string;
  reference: string;
};

export type PurposeApproval = Common & {
  kind: "purpose";
  action: "activate" | "deactivate" | "reactivate";
  name: string;
  /** Whole rupiah per student; null when there is no cap. */
  maxAmount: number | null;
  uses: number;
  held: number | null;
};

export type CorrectionApproval = Common & {
  kind: "correction";
  student: string | null;
  className: string | null;
  receiptNumber: string | null;
  /** Whole rupiah on the receipt. */
  before: number;
  /** Whole rupiah it should have been; null cancels the deposit. */
  after: number | null;
  reason: string;
};

export type ApprovalItem = PaymentApproval | PurposeApproval | CorrectionApproval;

/** A rejection always says why (spec 0013 FR-003, FR-022). */
export type Decision = { approve: true } | { approve: false; reason: string };

export interface ApprovalRepository {
  /** Everything of these kinds that waits for a decision, the longest wait first. */
  pending(unit: string, kinds: readonly ApprovalKind[]): Promise<ApprovalItem[]>;
  decide(item: ApprovalItem, decision: Decision, headers: WriteHeaders): Promise<void>;
}

export const itemKey = (item: Pick<ApprovalItem, "kind" | "id">) => `${item.kind}:${item.id}`;

export const minReason = 10;

/** Money that is no longer there cannot be paid; the server refuses it too (FR-023). */
export const isShort = (item: ApprovalItem) =>
  item.kind === "payment" && item.held !== null && item.held < item.amount;

export type ApprovalTab = "payments" | "purposes" | "policies" | "documents";
export type ApprovalDecision = "approved" | "rejected";

type PaymentApprovalItem = {
  id: string;
  tab: "payments";
  purpose: string;
  /** Whole rupiah integer. */
  amount: number;
  /** Whole rupiah integer available for this purpose. */
  payable: number;
  from: string;
  recipient: string;
  reference: string;
  proposer: string;
  at: string;
};

type PurposeApprovalItem = {
  id: string;
  tab: "purposes";
  actionLabel: string;
  name: string;
  /** Optional whole rupiah integer limit per student. */
  max?: number;
  uses: number;
  proposer: string;
  reason?: string;
};

type PolicyApprovalItem = {
  id: string;
  tab: "policies";
  module: string;
  label: string;
  from: string;
  to: string;
  effective: string;
  proposer: string;
  reason: string;
};

type DocumentApprovalItem = {
  id: string;
  tab: "documents";
  title: string;
  templateName: string;
  scope: string;
  number?: string;
  proposer: string;
  updated: string;
};

export type ApprovalItem =
  | PaymentApprovalItem
  | PurposeApprovalItem
  | PolicyApprovalItem
  | DocumentApprovalItem;

export type DecisionRecord = {
  decision: ApprovalDecision;
  reason?: string;
};

export interface ApprovalRepository {
  list(): ApprovalItem[];
  decisions(): Record<string, DecisionRecord>;
  decide(id: string, decision: ApprovalDecision, reason?: string): Record<string, DecisionRecord>;
}

/**
 * Maker-checker rule: the proposer can never approve or reject their own submission.
 * Rejections require a non-empty reason (spec 0013 FR-003, FR-022; 0010 UX-003).
 */
export function canDecideApproval(
  item: Pick<ApprovalItem, "proposer">,
  viewerName: string | null,
  canApprove: boolean,
): boolean {
  return canApprove && viewerName !== item.proposer;
}

export function isValidDecision(decision: ApprovalDecision, reason?: string): boolean {
  if (decision === "approved") return true;
  return Boolean(reason && reason.trim().length > 0);
}

import type {
  FeeAgingBucket,
  FeeCorrection,
  FeeDecision,
  FeeHandover,
  FeeInvoice,
  FeePlan,
  FeeOpeningPreviewRow,
  FeeReceipt,
  FeeRelief,
} from "@cendekia/api-client/finance";
import { formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import type { BadgeTone } from "@cendekia/ui/components/badge";

type Words<T extends string> = Record<T, () => string>;
type State = { label: () => string; tone: BadgeTone };

export const kinds: Words<FeeInvoice["kind"]> = {
  spp: m.fee_kind_spp,
  admission: m.fee_kind_admission,
  reenrolment: m.fee_kind_reenrolment,
  activity: m.fee_kind_activity,
  opening_arrear: m.fee_kind_opening_arrear,
};
export const planStates: Record<FeePlan["status"], State> = {
  draft: { label: m.fee_plan_draft, tone: "warning" },
  published: { label: m.fee_plan_published, tone: "success" },
  archived: { label: m.fee_plan_archived, tone: "neutral" },
};
export const invoiceStates: Record<FeeInvoice["status"], State> = {
  open: { label: m.fee_status_open, tone: "neutral" },
  partial: { label: m.fee_status_partial, tone: "info" },
  paid: { label: m.fee_status_paid, tone: "success" },
  waived: { label: m.fee_status_waived, tone: "neutral" },
};
export const channels: Words<NonNullable<FeeReceipt["channel"]>> = {
  cash: m.fee_channel_cash,
  bank_transfer: m.fee_channel_bank_transfer,
  online: m.fee_channel_online,
};
export const receiptKinds: Words<FeeReceipt["kind"]> = {
  payment: m.fee_receipt_payment,
  contribution: m.fee_receipt_contribution,
  payment_reversal: m.fee_receipt_payment_reversal,
  contribution_reversal: m.fee_receipt_contribution_reversal,
  invoice_credit: m.fee_receipt_invoice_credit,
  payment_refund: m.fee_receipt_payment_refund,
};
export const correctionKinds: Words<FeeCorrection["kind"]> = {
  invoice_credit: m.fee_correction_invoice_credit,
  payment_reversal: m.fee_correction_payment_reversal,
  payment_session_reversal: m.fee_correction_payment_session_reversal,
  contribution_reversal: m.fee_correction_contribution_reversal,
};
const correctionReasons: Words<FeeCorrection["reason"]> = {
  authorised_relief: m.fee_reason_authorised_relief,
  billing_error: m.fee_reason_billing_error,
  pupil_withdrawn: m.fee_reason_pupil_withdrawn,
  duplicate_record: m.fee_reason_duplicate_record,
  wrong_allocation: m.fee_reason_wrong_allocation,
  wrong_custody: m.fee_reason_wrong_custody,
};
export const reasonWords = correctionReasons;
/**
 * The reasons that fit what is being corrected, so nobody picks one the approver has to refuse. A payment on the wrong
 * bill is not offered: its money then waits to be recorded again, and the desk cannot do that yet.
 */
export const reasonsFor: Record<FeeCorrection["kind"], FeeCorrection["reason"][]> = {
  invoice_credit: ["billing_error", "authorised_relief", "pupil_withdrawn"],
  payment_reversal: ["duplicate_record", "wrong_custody"],
  payment_session_reversal: ["duplicate_record", "wrong_custody"],
  contribution_reversal: ["duplicate_record", "wrong_custody"],
};
/** After these the money stays with the school and waits to be recorded on the right bill. */
export const recordedAgain: FeeCorrection["reason"][] = ["wrong_allocation", "billing_error"];
export const proposalStates: Record<FeeCorrection["status"], State> = {
  proposed: { label: m.fee_proposal_proposed, tone: "warning" },
  approved: { label: m.fee_proposal_approved, tone: "success" },
  rejected: { label: m.fee_proposal_rejected, tone: "danger" },
};
export const decisionReasons: Words<FeeDecision["decisionReason"]> = {
  evidence_confirmed: m.fee_decision_evidence_confirmed,
  evidence_insufficient: m.fee_decision_evidence_insufficient,
  duplicate: m.fee_decision_duplicate,
  policy_mismatch: m.fee_decision_policy_mismatch,
};
export const arrearProblems: Record<
  Exclude<FeeOpeningPreviewRow["rowStatus"], "valid">,
  () => string
> = {
  not_found: m.fee_arrear_not_found,
  duplicate_reference: m.fee_arrear_duplicate,
  kind_not_authorised: m.fee_arrear_kind,
  processing_refused: m.fee_run_refused,
  invalid_date: m.fee_arrear_date,
};
export const reliefStates: Record<FeeRelief["status"], State> = {
  ...proposalStates,
  approved: { label: m.fee_relief_active, tone: "success" },
  partially_revoked: { label: m.fee_relief_status_partially_revoked, tone: "neutral" },
  revoked: { label: m.fee_relief_status_revoked, tone: "neutral" },
};
export const reliefReasons: Words<FeeRelief["reason"]> = {
  sibling: m.fee_relief_sibling,
  orphan: m.fee_relief_orphan,
  scholarship: m.fee_relief_scholarship,
  kip_pip: m.fee_relief_kip_pip,
  other: m.fee_relief_other,
};
export const stopReasons: Words<NonNullable<FeeRelief["revocationReason"]>> = {
  eligibility_ended: m.fee_relief_eligibility_ended,
  sibling_left: m.fee_relief_sibling_left,
  policy_change: m.fee_relief_policy_change,
  administrative_error: m.fee_relief_administrative_error,
};
export const reliefModes: Words<FeeRelief["terms"]["mode"]> = {
  amount: m.fee_relief_mode_amount,
  rate: m.fee_relief_mode_rate,
  waiver: m.fee_relief_mode_waiver,
};
export function reliefTerms({ mode, amount, basisPoints }: FeeRelief["terms"]) {
  if (mode === "waiver") return m.fee_status_waived();
  return mode === "amount"
    ? formatRupiah(amount ?? 0)
    : m.fee_relief_percent({ percent: formatNumber((basisPoints ?? 0) / 100) });
}
export const buckets: Words<FeeAgingBucket["bucket"]> = {
  current: m.fee_bucket_current,
  days_1_30: m.fee_bucket_days_1_30,
  days_31_60: m.fee_bucket_days_31_60,
  days_61_90: m.fee_bucket_days_61_90,
  days_over_90: m.fee_bucket_days_over_90,
};
export const handoverStates: Record<FeeHandover["status"], State> = {
  open: { label: m.fee_handover_open, tone: "info" },
  disputed: { label: m.fee_handovers_disputed, tone: "warning" },
  settled: { label: m.fee_handover_settled, tone: "success" },
  settled_short: { label: m.fee_handover_settled_short, tone: "warning" },
  returned: { label: m.fee_handover_returned, tone: "neutral" },
};
export const streams: Words<FeeHandover["stream"]> = {
  fees: m.fee_stream_fees,
  contributions: m.fee_stream_contributions,
};
export const options = <T extends string>(words: Words<T>, only?: readonly T[]) =>
  (only ?? (Object.keys(words) as T[])).map((value) => ({ value, label: words[value]() }));

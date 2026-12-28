import type { GatewayPayment } from "@cendekia/api-client/finance";
import { m } from "@cendekia/i18n/messages";

export const channelName = (channel: GatewayPayment["channel"]) =>
  channel === "va" ? m.fee_online_va() : m.fee_online_qr();

export const refundReasons = {
  excess: m.fee_online_excess_reason,
  duplicate: m.fee_online_duplicate,
  unallocated: m.fee_online_unallocated,
};

export const refundStates = {
  pending: { label: m.fee_proposal_proposed, tone: "warning" },
  approved: { label: m.fee_proposal_approved, tone: "info" },
  completed: { label: m.fee_online_refund_completed, tone: "success" },
  failed: { label: m.fee_online_refund_failed, tone: "danger" },
  rejected: { label: m.fee_proposal_rejected, tone: "neutral" },
} as const;

export const settlementStates = {
  matched: { label: m.fee_online_matched },
  waiting: { label: m.fee_online_waiting, help: m.fee_online_waiting_help },
  conflict: { label: m.fee_online_difference, help: m.fee_online_conflict_help },
  bank: { label: m.fee_online_bank, help: m.fee_online_bank_help },
  payment: { label: m.fee_online_payment, help: m.fee_online_payment_help },
  refund: { label: m.fee_online_refund, help: m.fee_online_refund_help },
  fee: { label: m.fee_online_fee, help: m.fee_online_fee_help },
  net: { label: m.fee_online_mismatch, help: m.fee_online_net_help },
};

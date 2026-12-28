import type {
  CollectionRefundCreate,
  FeeDecision,
  GatewayPayment,
  GatewayReconciliation,
} from "@cendekia/api-client/finance";

export function refundReason(reason?: GatewayPayment["reason"]): CollectionRefundCreate["reason"] {
  return reason === "excess" || reason === "duplicate" ? reason : "unallocated";
}

export function refundFits(available: number, amount: number) {
  return Number.isSafeInteger(amount) && amount > 0 && amount <= available;
}

export function refundDecision(
  disputed: boolean,
  reason?: FeeDecision["decisionReason"],
): FeeDecision | undefined {
  if (!reason) return undefined;
  if (reason === "evidence_confirmed") {
    if (disputed) return undefined;
    return { decision: "approve", decisionReason: reason };
  }
  return { decision: "reject", decisionReason: reason };
}

export function heldAfterReturns({
  captured,
  applied,
  refunded,
}: Pick<GatewayReconciliation, "captured" | "applied" | "refunded">) {
  return captured - applied - refunded;
}

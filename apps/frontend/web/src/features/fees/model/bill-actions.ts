import type { CollectionInstruction } from "@cendekia/api-client/finance";

/** The server decides if it can issue. A payment already under review needs the school first. */
export function billActions(
  status: CollectionInstruction["status"],
  balance: number,
  canPay: boolean,
) {
  return {
    request: canPay && balance > 0 && status !== "review" && status !== "paid",
    refresh: status === "pending" || status === "review",
    reloadBills: status === "partial" || status === "paid" || status === "changed",
  };
}

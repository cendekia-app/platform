import type { FeeAccess } from "~/features/fees";
import { useCanDecide, useReadPermission } from "~/features/shell";

/** What the signed-in person may do with fees on the page at `route`. */
export function useFeeAccess(route: string): FeeAccess {
  return {
    createPlan: useCanDecide(route, "finance.fee_plan.create"),
    publishPlan: useCanDecide(route, "finance.fee_plan.publish"),
    issue: useCanDecide(route, "finance.fee_bill_run.issue"),
    pay: useCanDecide(route, "finance.fee_payment.record"),
    receipts: useReadPermission("finance.fee_receipt.read"),
    corrections: useReadPermission("finance.fee_correction.read"),
    correct: useCanDecide(route, "finance.fee_correction.propose"),
    decideCorrection: useCanDecide(route, "finance.fee_correction.decide"),
    propose: useCanDecide(route, "finance.fee_relief.propose"),
    decideRelief: useCanDecide(route, "finance.fee_relief.decide"),
    arrears: useReadPermission("finance.fee_opening_arrear.read"),
    proposeArrears: useCanDecide(route, "finance.fee_opening_arrear.propose"),
    decideArrears: useCanDecide(route, "finance.fee_opening_arrear.decide"),
    aging: useReadPermission("finance.fee_aging.read"),
    contribute: useCanDecide(route, "finance.fee_contribution.record"),
    cash: useReadPermission("finance.fee_cash.read"),
    submit: useCanDecide(route, "finance.fee_handover.submit"),
    count: useCanDecide(route, "finance.fee_handover.count"),
    resolve: useCanDecide(route, "finance.fee_handover.resolve"),
    deposits: useReadPermission("finance.fee_deposit.read"),
    deposit: useCanDecide(route, "finance.fee_deposit.record"),
    // The server lets only a treasurer credit a bank account; the same person records deposits.
    bank: useCanDecide(route, "finance.fee_deposit.record"),
  };
}

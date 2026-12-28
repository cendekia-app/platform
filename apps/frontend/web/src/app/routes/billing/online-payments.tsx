import { createFileRoute } from "@tanstack/react-router";

import { OnlinePaymentsPage } from "~/features/fees";
import {
  useCanAct,
  useCanDecide,
  useIsReleased,
  useReadPermission,
  useScopeUnit,
} from "~/features/shell";

function OnlinePayments() {
  const unit = useScopeUnit();
  const route = "/billing/online-payments";
  const enabled = useIsReleased("finance.fees");
  const bankStatements = useIsReleased("finance.bank_statements");
  const access = {
    receipt: useReadPermission("finance.fee_receipt.read"),
    refunds: useReadPermission("finance.collection_refund.read"),
    reviews: useReadPermission("finance.gateway_reconciliation.read"),
    settlements: useReadPermission("finance.gateway_settlement.read"),
    request: useCanAct(route, "finance.collection_refund.create") && enabled,
    decide: useCanDecide(route, "finance.collection_refund.decide") && enabled,
    importBank:
      useCanAct("/billing/bank-statements", "finance.gateway_bank_import.create") &&
      enabled &&
      bankStatements,
    check: useCanAct(route, "finance.gateway_reconciliation.retry") && enabled,
  };
  return <OnlinePaymentsPage key={unit} unit={unit} access={access} />;
}
export const Route = createFileRoute("/billing/online-payments")({ component: OnlinePayments });

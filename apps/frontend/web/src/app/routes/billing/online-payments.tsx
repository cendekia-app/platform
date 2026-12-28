import { createFileRoute } from "@tanstack/react-router";

import { OnlinePaymentsPage } from "~/features/fees";
import { useReadPermission, useScopeUnit } from "~/features/shell";

function OnlinePayments() {
  const unit = useScopeUnit();
  const receipt = useReadPermission("finance.fee_receipt.read");
  return <OnlinePaymentsPage key={unit} unit={unit} receipt={receipt} />;
}
export const Route = createFileRoute("/billing/online-payments")({ component: OnlinePayments });

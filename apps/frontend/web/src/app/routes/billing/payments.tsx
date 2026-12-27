import { createFileRoute } from "@tanstack/react-router";

import { PaymentsPage } from "~/features/fees";
import { useScopeUnit } from "~/features/shell";

import { useFeeAccess } from "./-fee-access";

function FeePaymentsPage() {
  return <PaymentsPage unit={useScopeUnit()} can={useFeeAccess("/billing/payments")} />;
}
export const Route = createFileRoute("/billing/payments")({ component: FeePaymentsPage });

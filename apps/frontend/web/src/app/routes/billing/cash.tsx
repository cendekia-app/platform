import { createFileRoute } from "@tanstack/react-router";

import { CashPage } from "~/features/fees";
import { useScopeUnit } from "~/features/shell";

import { useFeeAccess } from "./-fee-access";

function FeeCashPage() {
  return <CashPage unit={useScopeUnit()} can={useFeeAccess("/billing/cash")} />;
}
export const Route = createFileRoute("/billing/cash")({ component: FeeCashPage });

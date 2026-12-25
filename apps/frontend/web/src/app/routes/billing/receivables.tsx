import { createFileRoute } from "@tanstack/react-router";

import { ReceivablesPage } from "~/features/fees";
import { useScopeUnit } from "~/features/shell";

import { useFeeAccess } from "./-fee-access";

function FeeReceivablesPage() {
  return <ReceivablesPage unit={useScopeUnit()} can={useFeeAccess("/billing/receivables")} />;
}
export const Route = createFileRoute("/billing/receivables")({ component: FeeReceivablesPage });

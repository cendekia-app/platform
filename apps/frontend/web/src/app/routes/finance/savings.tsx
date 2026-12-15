import { createFileRoute } from "@tanstack/react-router";

import { SavingsPage } from "~/features/savings";
import { useCanAct, useFeatureEntitlementState } from "~/features/shell";

function SavingsRoute() {
  const path = "/finance/savings";
  const canDeposit = useCanAct(path, "finance.deposit.create");
  const isModuleLapsed = useFeatureEntitlementState(path) === "read_only";
  return <SavingsPage canDeposit={canDeposit} isModuleLapsed={isModuleLapsed} />;
}

export const Route = createFileRoute("/finance/savings")({
  component: SavingsRoute,
});

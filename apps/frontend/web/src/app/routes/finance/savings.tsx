import { createFileRoute } from "@tanstack/react-router";

import { SavingsPage } from "~/features/savings";
import { useCanAct, useResolvedUnitId } from "~/features/shell";

function SavingsRoute() {
  const canDeposit = useCanAct("/finance/savings", "finance.deposit.create");
  const resolvedUnit = useResolvedUnitId();
  return <SavingsPage canDeposit={canDeposit} offlineUnit={canDeposit ? resolvedUnit : null} />;
}

export const Route = createFileRoute("/finance/savings")({
  component: SavingsRoute,
});

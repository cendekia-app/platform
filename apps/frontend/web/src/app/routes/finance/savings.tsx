import { createFileRoute } from "@tanstack/react-router";

import { SavingsPage } from "~/features/savings";
import { useCanAct } from "~/features/shell";

function SavingsRoute() {
  return <SavingsPage canDeposit={useCanAct("/finance/savings", "finance.deposit.create")} />;
}

export const Route = createFileRoute("/finance/savings")({
  component: SavingsRoute,
});

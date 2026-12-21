import { createFileRoute } from "@tanstack/react-router";

import { SavingsPage } from "~/features/savings";
import { usePageAccess } from "~/features/shell";

function SavingsRoute() {
  const { canAct, state } = usePageAccess("/finance/savings", "finance.deposit.create");
  return <SavingsPage canDeposit={canAct} isModuleLapsed={state === "read_only"} />;
}

export const Route = createFileRoute("/finance/savings")({
  component: SavingsRoute,
});

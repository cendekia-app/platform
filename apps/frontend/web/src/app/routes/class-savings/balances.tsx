import { createFileRoute } from "@tanstack/react-router";

import { ClassSavingsPage } from "~/features/class-savings";
import { useCanAct } from "~/features/shell";

function ClassRoute() {
  const canExport = useCanAct("/class-savings/balances", "finance.report.export");
  const canDeposit = useCanAct("/finance/savings", "finance.deposit.create");
  return <ClassSavingsPage view="balances" canExport={canExport} canDeposit={canDeposit} />;
}
export const Route = createFileRoute("/class-savings/balances")({ component: ClassRoute });

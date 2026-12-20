import { createFileRoute } from "@tanstack/react-router";

import { ClassSavingsPage } from "~/features/class-savings";
import { AccountsLiveLookup } from "~/features/savings-accounts";
import { useCanAct } from "~/features/shell";
import { useActiveUnit, useClassScope } from "~/hooks";
import { useRepositories } from "~/providers/repositories";

function ClassRoute() {
  const canExport = useCanAct("/class-savings/balances", "finance.report.export");
  const canDeposit = useCanAct("/finance/savings", "finance.deposit.create");
  const [unit] = useActiveUnit();
  const { classGroupId } = useClassScope();
  const { classBalances } = useRepositories();
  if (classBalances && unit) {
    return (
      <AccountsLiveLookup
        repository={classBalances}
        key={unit + ":" + classGroupId}
        unitId={unit}
      />
    );
  }
  return <ClassSavingsPage view="balances" canExport={canExport} canDeposit={canDeposit} />;
}
export const Route = createFileRoute("/class-savings/balances")({ component: ClassRoute });

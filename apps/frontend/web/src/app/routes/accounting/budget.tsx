import { createFileRoute } from "@tanstack/react-router";

import { BudgetPage } from "~/features/accounting";
import { useCanWrite, useScopeUnit } from "~/features/shell";

const path = "/accounting/budget";
function BudgetRoute() {
  const can = {
    setUp: useCanWrite(path, "accounting.book.update"),
    plan: useCanWrite(path, "accounting.budget.update"),
    approve: useCanWrite(path, "accounting.budget.approve"),
  };
  return <BudgetPage unit={useScopeUnit()} can={can} />;
}
export const Route = createFileRoute("/accounting/budget")({ component: BudgetRoute });

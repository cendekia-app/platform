import { createFileRoute } from "@tanstack/react-router";

import { ClassSavingsPage } from "~/features/class-savings";
import { useCanAct } from "~/features/shell";

function ClassRoute() {
  const canExport = useCanAct("/class-savings/balances", "finance.report.export");
  return <ClassSavingsPage view="balances" canExport={canExport} />;
}
export const Route = createFileRoute("/class-savings/balances")({ component: ClassRoute });

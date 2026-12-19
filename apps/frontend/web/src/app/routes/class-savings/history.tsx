import { createFileRoute } from "@tanstack/react-router";

import { ClassSavingsPage } from "~/features/class-savings";
import { useCanAct } from "~/features/shell";

function ClassRoute() {
  const canExport = useCanAct("/class-savings/history", "finance.report.export");
  return <ClassSavingsPage view="history" canExport={canExport} />;
}
export const Route = createFileRoute("/class-savings/history")({ component: ClassRoute });

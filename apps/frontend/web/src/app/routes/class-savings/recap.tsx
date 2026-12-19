import { createFileRoute } from "@tanstack/react-router";

import { ClassSavingsPage } from "~/features/class-savings";
import { useCanAct } from "~/features/shell";

function ClassRoute() {
  const canExport = useCanAct("/class-savings/recap", "finance.report.export");
  return <ClassSavingsPage view="recap" canExport={canExport} />;
}
export const Route = createFileRoute("/class-savings/recap")({ component: ClassRoute });

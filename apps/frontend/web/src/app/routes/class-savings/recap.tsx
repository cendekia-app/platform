import { createFileRoute } from "@tanstack/react-router";

import { LiveReports } from "~/features/reports";
import { useCanAct } from "~/features/shell";
function ClassRoute() {
  return (
    <LiveReports recap canExport={useCanAct("/class-savings/recap", "finance.report.export")} />
  );
}
export const Route = createFileRoute("/class-savings/recap")({ component: ClassRoute });

import { createFileRoute } from "@tanstack/react-router";

import { ReportsPage } from "~/features/reports";
import { useCanAct } from "~/features/shell";

function ReportsRoute() {
  return <ReportsPage canExport={useCanAct("/bookkeeping/reports", "finance.report.read")} />;
}

export const Route = createFileRoute("/bookkeeping/reports")({ component: ReportsRoute });

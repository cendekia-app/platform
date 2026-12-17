import { createFileRoute } from "@tanstack/react-router";

import { WeeklyReportPage } from "~/features/reports";
import { useCanAct } from "~/features/shell";

function WeeklyReportRoute() {
  return (
    <WeeklyReportPage canExport={useCanAct("/bookkeeping/weekly", "finance.weekly_report.read")} />
  );
}

export const Route = createFileRoute("/bookkeeping/weekly")({ component: WeeklyReportRoute });

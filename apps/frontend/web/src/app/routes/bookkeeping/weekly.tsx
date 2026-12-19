import { createFileRoute } from "@tanstack/react-router";

import { WeeklyReportPage } from "~/features/reports";
import { useCanAct } from "~/features/shell";

function WeeklyReportRoute() {
  const canExport = useCanAct("/bookkeeping/weekly", "finance.weekly_report.create");
  return <WeeklyReportPage canExport={import.meta.env.VITE_API_MOCK === "true" && canExport} />;
}

export const Route = createFileRoute("/bookkeeping/weekly")({ component: WeeklyReportRoute });

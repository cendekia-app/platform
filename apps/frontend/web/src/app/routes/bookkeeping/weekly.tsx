import { createFileRoute } from "@tanstack/react-router";

import { LiveWeekly, WeeklyReportPage } from "~/features/reports";
import { useCanAct } from "~/features/shell";

function WeeklyReportRoute() {
  const canExport = useCanAct("/bookkeeping/weekly", "finance.weekly_report.create");
  if (import.meta.env.VITE_API_MOCK !== "true") return <LiveWeekly />;
  return <WeeklyReportPage canExport={import.meta.env.VITE_API_MOCK === "true" && canExport} />;
}

export const Route = createFileRoute("/bookkeeping/weekly")({ component: WeeklyReportRoute });

import { createFileRoute } from "@tanstack/react-router";

import { ClassSavingsPage } from "~/features/class-savings";
import { LiveReports } from "~/features/reports";
import { useCanAct } from "~/features/shell";

function ClassRoute() {
  const canExport = useCanAct("/class-savings/recap", "finance.report.export");
  if (import.meta.env.VITE_API_MOCK !== "true")
    return <LiveReports label="" recap canExport={canExport} />;
  return <ClassSavingsPage view="recap" canExport={canExport} />;
}
export const Route = createFileRoute("/class-savings/recap")({ component: ClassRoute });

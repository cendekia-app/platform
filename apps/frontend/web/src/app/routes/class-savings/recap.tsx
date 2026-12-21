import { createFileRoute } from "@tanstack/react-router";

import { ClassSavingsPage } from "~/features/class-savings";
import { LiveReports } from "~/features/reports";
import { useCanAct } from "~/features/shell";
import { useRepositories } from "~/providers/repositories";

function ClassRoute() {
  const { classSavings } = useRepositories();
  const canExport = useCanAct("/class-savings/recap", "finance.report.export");
  if (!classSavings) return <LiveReports label="" recap canExport={canExport} />;
  return <ClassSavingsPage view="recap" canExport={canExport} />;
}
export const Route = createFileRoute("/class-savings/recap")({ component: ClassRoute });

import { createFileRoute } from "@tanstack/react-router";

import { LiveReports, ReportsPage } from "~/features/reports";
import { useCanAct, useReadPermission, useAccountIdentity } from "~/features/shell";

function ReportsRoute() {
  const { scope, roles } = useAccountIdentity();
  const canExport = useCanAct("/bookkeeping/reports", "finance.report.create");
  const reportExport = useReadPermission("finance.report.export");
  if (import.meta.env.VITE_API_MOCK !== "true")
    return (
      <LiveReports
        label={scope}
        canExport={reportExport && !roles.some((r) => r.key === "foundation_board")}
      />
    );
  return (
    <ReportsPage
      unitLabel={scope}
      showSummary={roles.some((role) => role.key === "principal")}
      canExport={import.meta.env.VITE_API_MOCK === "true" && canExport}
    />
  );
}

export const Route = createFileRoute("/bookkeeping/reports")({ component: ReportsRoute });

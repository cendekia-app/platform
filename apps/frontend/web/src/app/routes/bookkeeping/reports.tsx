import { createFileRoute } from "@tanstack/react-router";

import { LiveReports } from "~/features/reports";
import { useReadPermission, useAccountIdentity } from "~/features/shell";

function ReportsRoute() {
  const { roles } = useAccountIdentity();
  const reportExport = useReadPermission("finance.report.export");
  return (
    <LiveReports canExport={reportExport && !roles.some((r) => r.key === "foundation_board")} />
  );
}

export const Route = createFileRoute("/bookkeeping/reports")({ component: ReportsRoute });

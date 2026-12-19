import { createFileRoute } from "@tanstack/react-router";

import { ReportsPage } from "~/features/reports";
import { useCanAct, useAccountIdentity } from "~/features/shell";

function ReportsRoute() {
  const { scope, roles } = useAccountIdentity();
  const canExport = useCanAct("/bookkeeping/reports", "finance.report.create");
  return (
    <ReportsPage
      unitLabel={scope}
      showSummary={roles.some((role) => role.key === "principal")}
      canExport={import.meta.env.VITE_API_MOCK === "true" && canExport}
    />
  );
}

export const Route = createFileRoute("/bookkeeping/reports")({ component: ReportsRoute });

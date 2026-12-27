import { createFileRoute } from "@tanstack/react-router";

import { LiveReconciliation, ReconciliationPage } from "~/features/reports";
import { useCanAct, useReadPermission, useHomeContext } from "~/features/shell";

function ReconciliationRoute() {
  const { home } = useHomeContext();
  const canExport = useCanAct("/bookkeeping/reconciliation", "finance.reconciliation.create");
  const exportReports = useReadPermission("finance.report.export");
  if (import.meta.env.VITE_API_MOCK !== "true")
    return <LiveReconciliation allowed={!!home?.canReadLedger} canExport={exportReports} />;
  return <ReconciliationPage canExport={import.meta.env.VITE_API_MOCK === "true" && canExport} />;
}

export const Route = createFileRoute("/bookkeeping/reconciliation")({
  component: ReconciliationRoute,
});

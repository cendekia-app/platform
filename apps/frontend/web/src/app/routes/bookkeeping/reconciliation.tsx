import { createFileRoute } from "@tanstack/react-router";

import { LiveReconciliation } from "~/features/reports";
import { useReadPermission, useHomeContext } from "~/features/shell";

function ReconciliationRoute() {
  const { home } = useHomeContext();
  const exportReports = useReadPermission("finance.report.export");
  return <LiveReconciliation allowed={!!home?.canReadLedger} canExport={exportReports} />;
}

export const Route = createFileRoute("/bookkeeping/reconciliation")({
  component: ReconciliationRoute,
});

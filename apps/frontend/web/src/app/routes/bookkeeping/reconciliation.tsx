import { createFileRoute } from "@tanstack/react-router";

import { LedgerStatus, ReconciliationPage } from "~/features/reports";
import { useCanAct, useHomeContext } from "~/features/shell";

function ReconciliationRoute() {
  const { home } = useHomeContext();
  const canExport = useCanAct("/bookkeeping/reconciliation", "finance.reconciliation.create");
  if (import.meta.env.VITE_API_MOCK !== "true")
    return <LedgerStatus detail allowed={!!home?.canReadLedger} />;
  return <ReconciliationPage canExport={import.meta.env.VITE_API_MOCK === "true" && canExport} />;
}

export const Route = createFileRoute("/bookkeeping/reconciliation")({
  component: ReconciliationRoute,
});

import { createFileRoute } from "@tanstack/react-router";

import { ReconciliationPage } from "~/features/reports";
import { useCanAct } from "~/features/shell";

function ReconciliationRoute() {
  const canExport = useCanAct("/bookkeeping/reconciliation", "finance.reconciliation.create");
  return <ReconciliationPage canExport={import.meta.env.VITE_API_MOCK === "true" && canExport} />;
}

export const Route = createFileRoute("/bookkeeping/reconciliation")({
  component: ReconciliationRoute,
});

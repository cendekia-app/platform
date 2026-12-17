import { createFileRoute } from "@tanstack/react-router";

import { ReconciliationPage } from "~/features/reports";
import { useCanAct } from "~/features/shell";

function ReconciliationRoute() {
  return (
    <ReconciliationPage
      canExport={useCanAct("/bookkeeping/reconciliation", "finance.reconciliation.read")}
    />
  );
}

export const Route = createFileRoute("/bookkeeping/reconciliation")({
  component: ReconciliationRoute,
});

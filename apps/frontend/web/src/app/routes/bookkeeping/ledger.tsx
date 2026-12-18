import { createFileRoute } from "@tanstack/react-router";

import { LedgerPage } from "~/features/ledger";
import { useCanAct } from "~/features/shell";
import { useActiveUnit } from "~/hooks";

function BookkeepingLedgerRoute() {
  const [unit] = useActiveUnit();
  const canAct = useCanAct("/bookkeeping/ledger", "finance.business_day.write");
  const demoWrite = useCanAct("/bookkeeping/ledger", "finance.business_day.create");
  return (
    <LedgerPage
      key={unit}
      canAct={canAct || (import.meta.env.VITE_API_MOCK === "true" && demoWrite)}
    />
  );
}

export const Route = createFileRoute("/bookkeeping/ledger")({
  component: BookkeepingLedgerRoute,
});

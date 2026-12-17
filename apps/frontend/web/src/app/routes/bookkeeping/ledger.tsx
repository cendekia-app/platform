import { createFileRoute } from "@tanstack/react-router";

import { LedgerPage } from "~/features/ledger";
import { useCanAct } from "~/features/shell";
import { useActiveUnit } from "~/hooks";

function BookkeepingLedgerRoute() {
  const [unit] = useActiveUnit();
  const canAct = useCanAct("/bookkeeping/ledger", "finance.business_day.write");
  return <LedgerPage key={unit} canAct={canAct} />;
}

export const Route = createFileRoute("/bookkeeping/ledger")({
  component: BookkeepingLedgerRoute,
});

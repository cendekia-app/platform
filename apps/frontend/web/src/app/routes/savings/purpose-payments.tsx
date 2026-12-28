import { createFileRoute } from "@tanstack/react-router";

import { PurposePaymentsPage } from "~/features/purpose-payments";
import { useCanAct } from "~/features/shell";
import { useActiveUnit } from "~/hooks";

function PurposePaymentsRoute() {
  const [unit] = useActiveUnit();
  return (
    <PurposePaymentsPage
      key={unit}
      unit={unit ?? null}
      canCreate={useCanAct("/savings/purpose-payments", "finance.purpose_payment.create")}
    />
  );
}

export const Route = createFileRoute("/savings/purpose-payments")({
  component: PurposePaymentsRoute,
});

import { createFileRoute } from "@tanstack/react-router";

import { DeductionsPage } from "~/features/deductions";
import { useCanAct } from "~/features/shell";
import { useActiveUnit } from "~/hooks";

function DeductionsRoute() {
  const [unit] = useActiveUnit();
  return (
    <DeductionsPage
      key={unit}
      unit={unit ?? null}
      canCreate={useCanAct("/savings/deductions", "finance.deduction.create")}
      canApprove={useCanAct("/savings/deductions", "finance.deduction.approve")}
      canCancel={useCanAct("/savings/deductions", "finance.deduction.cancel")}
    />
  );
}

export const Route = createFileRoute("/savings/deductions")({ component: DeductionsRoute });

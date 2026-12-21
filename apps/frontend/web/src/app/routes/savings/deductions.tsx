import { useQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";

import { DeductionsPage } from "~/features/deductions";
import { LiveDeductions } from "~/features/savings-requests";
import { shellQueryKey, useCanAct } from "~/features/shell";
import { useActiveUnit } from "~/hooks";
import { useRepositories } from "~/providers/repositories";

function DeductionsRoute() {
  const [unit] = useActiveUnit();
  const { shell, savingsDesk } = useRepositories();
  const { data } = useQuery({
    queryKey: [...shellQueryKey, "workspace"],
    queryFn: () => shell.getWorkspace(),
    enabled: import.meta.env.VITE_API_MOCK === "true",
  });
  const canCreate = useCanAct("/savings/deductions", "finance.deduction.create");
  const canApprove = useCanAct("/savings/deductions", "finance.deduction.approve");
  const canCancel = useCanAct("/savings/deductions", "finance.deduction.cancel");

  const demoWrite = import.meta.env.VITE_API_MOCK === "true" && canCreate;
  if (unit && import.meta.env.VITE_API_MOCK !== "true")
    return (
      <LiveDeductions
        canApprove={canApprove}
        unit={unit}
        key={unit}
        canCreate={canCreate}
        canCancel={canCancel}
      />
    );
  return (
    <DeductionsPage
      key={unit}
      repository={savingsDesk?.(unit ?? null).deductions}
      viewerName={data?.person ?? null}
      canCreate={canCreate}
      canApprove={canApprove || demoWrite}
      canCancel={canCancel || demoWrite}
    />
  );
}

export const Route = createFileRoute("/savings/deductions")({ component: DeductionsRoute });

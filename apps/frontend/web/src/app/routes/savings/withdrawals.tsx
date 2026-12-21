import { useQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";

import { LiveWithdrawals } from "~/features/savings-requests";
import { shellQueryKey, useCanAct } from "~/features/shell";
import { WithdrawalsPage } from "~/features/withdrawals";
import { useActiveUnit } from "~/hooks";
import { useRepositories } from "~/providers/repositories";

function WithdrawalsRoute() {
  const [unit] = useActiveUnit();
  const { shell } = useRepositories();
  const { data } = useQuery({
    queryKey: [...shellQueryKey, "workspace"],
    queryFn: () => shell.getWorkspace(),
    enabled: import.meta.env.VITE_API_MOCK === "true",
  });
  const isDemo = import.meta.env.VITE_API_MOCK === "true";
  const canCreate = useCanAct("/savings/withdrawals", "finance.withdrawal.create") || isDemo;
  const canApprove = useCanAct("/savings/withdrawals", "finance.withdrawal.approve") || isDemo;
  const canCancel = useCanAct("/savings/withdrawals", "finance.withdrawal.cancel") || isDemo;
  const viewerName = data?.person ?? null;

  if (unit && !isDemo)
    return (
      <LiveWithdrawals
        key={unit}
        unit={unit}
        canCreate={canCreate}
        canApprove={canApprove}
        canCancel={canCancel}
      />
    );
  return (
    <WithdrawalsPage
      key={unit}
      viewerName={viewerName}
      canCreate={canCreate}
      canApprove={canApprove}
      canCancel={canCancel}
    />
  );
}

export const Route = createFileRoute("/savings/withdrawals")({ component: WithdrawalsRoute });

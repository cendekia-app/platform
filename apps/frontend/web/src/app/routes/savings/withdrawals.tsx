import { createFileRoute } from "@tanstack/react-router";

import { useCanAct } from "~/features/shell";
import { WithdrawalsPage } from "~/features/withdrawals";
import { useActiveUnit } from "~/hooks";

function WithdrawalsRoute() {
  const [unit] = useActiveUnit();
  return (
    <WithdrawalsPage
      key={unit}
      unit={unit ?? null}
      canCreate={useCanAct("/savings/withdrawals", "finance.withdrawal.create")}
      canApprove={useCanAct("/savings/withdrawals", "finance.withdrawal.approve")}
      canCancel={useCanAct("/savings/withdrawals", "finance.withdrawal.cancel")}
    />
  );
}

export const Route = createFileRoute("/savings/withdrawals")({ component: WithdrawalsRoute });

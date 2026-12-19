import { createFileRoute } from "@tanstack/react-router";

import { useCanAct } from "~/features/shell";
import { useShell } from "~/features/shell/hooks/use-shell";
import { routeAccess } from "~/features/shell/model/route-access";
import { TellerPage } from "~/features/teller";
function TellerPageRoute() {
  const { context } = useShell();
  const open = (path: string) => !!context && routeAccess(path, context) === "open";
  return (
    <TellerPage
      canHand={open("/teller-desk/handover")}
      canMine={open("/teller-desk/mine")}
      canWithdraw={open("/savings/withdrawals")}
      canWrite={useCanAct("/teller-desk/deposit", "finance.deposit.create")}
    />
  );
}
export const Route = createFileRoute("/teller-desk/deposit")({ component: TellerPageRoute });

import { createFileRoute } from "@tanstack/react-router";

import { useCanAct } from "~/features/shell";
import { TellerPage } from "~/features/teller";
function TellerPageRoute() {
  return <TellerPage canWrite={useCanAct("/teller-desk/deposit", "finance.deposit.create")} />;
}
export const Route = createFileRoute("/teller-desk/deposit")({ component: TellerPageRoute });

import { createFileRoute } from "@tanstack/react-router";

import { useCanAct } from "~/features/shell";
import { TellerCashPage } from "~/features/teller";
function TellerCashPageRoute() {
  return (
    <TellerCashPage canWrite={useCanAct("/teller-desk/handover", "finance.handover.create")} />
  );
}
export const Route = createFileRoute("/teller-desk/handover")({ component: TellerCashPageRoute });

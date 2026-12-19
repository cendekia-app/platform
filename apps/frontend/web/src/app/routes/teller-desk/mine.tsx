import { createFileRoute } from "@tanstack/react-router";

import { useShell } from "~/features/shell/hooks/use-shell";
import { routeAccess } from "~/features/shell/model/route-access";
import { TellerHistoryPage } from "~/features/teller";
function HistoryRoute() {
  const { context } = useShell();
  return (
    <TellerHistoryPage
      canHand={!!context && routeAccess("/teller-desk/handover", context) === "open"}
    />
  );
}
export const Route = createFileRoute("/teller-desk/mine")({ component: HistoryRoute });

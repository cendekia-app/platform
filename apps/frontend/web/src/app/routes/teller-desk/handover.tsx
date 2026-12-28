import { m } from "@cendekia/i18n/messages";
import { createFileRoute } from "@tanstack/react-router";

import { CustodyPage } from "~/features/custody";
import { useCanAct, useCustodyAccess } from "~/features/shell";
import { TellerCashPage } from "~/features/teller";
import { useActiveUnit } from "~/hooks";

function TellerCashPageRoute() {
  const [unit] = useActiveUnit();
  const grants = useCustodyAccess();
  const canWrite = useCanAct("/teller-desk/handover", "finance.handover.create");
  if (import.meta.env.VITE_API_MOCK === "true") return <TellerCashPage canWrite={canWrite} />;
  return (
    <CustodyPage
      key={unit}
      unit={unit}
      title={m.nav_cash_handover()}
      grants={{ ...grants, handover: canWrite }}
      loading={grants.loading}
    />
  );
}
export const Route = createFileRoute("/teller-desk/handover")({ component: TellerCashPageRoute });

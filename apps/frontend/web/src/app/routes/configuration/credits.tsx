import { createFileRoute } from "@tanstack/react-router";

import { CreditsPage } from "~/features/billing";
import { useCanAct, useScopeUnit } from "~/features/shell";
function CreditsRoute() {
  return (
    <CreditsPage
      unit={useScopeUnit()}
      canWrite={useCanAct("/configuration/credits", "billing.topup.create")}
    />
  );
}
export const Route = createFileRoute("/configuration/credits")({ component: CreditsRoute });

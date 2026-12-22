import { createFileRoute } from "@tanstack/react-router";

import { PoliciesPage } from "~/features/settings";
import { useCanAct } from "~/features/shell";
import { useShell } from "~/features/shell/hooks/use-shell";

const route = "/configuration/policies";

function PoliciesRoute() {
  return (
    <PoliciesPage
      canApprove={useCanAct(route, "setting.policy.approve")}
      canPropose={useCanAct(route, "setting.policy.propose")}
      accountId={useShell().workspace?.accountId}
    />
  );
}

export const Route = createFileRoute("/configuration/policies")({ component: PoliciesRoute });

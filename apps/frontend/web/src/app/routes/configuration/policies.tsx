import { createFileRoute } from "@tanstack/react-router";

import { PoliciesPage } from "~/features/settings";
import { useCanAct } from "~/features/shell";

const route = "/configuration/policies";

function PoliciesRoute() {
  return (
    <PoliciesPage
      canApprove={useCanAct(route, "setting.policy.approve")}
      canPropose={useCanAct(route, "setting.policy.propose")}
      canDemoWrite={useCanAct(route, "setting.policy.create")}
    />
  );
}

export const Route = createFileRoute("/configuration/policies")({ component: PoliciesRoute });

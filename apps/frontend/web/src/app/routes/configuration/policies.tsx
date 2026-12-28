import { createFileRoute } from "@tanstack/react-router";

import { PoliciesPage } from "~/features/settings";
import { useCanAct, useCanDecide, useIsOffered } from "~/features/shell";
import { useShell } from "~/features/shell/hooks/use-shell";

const route = "/configuration/policies";

function PoliciesRoute() {
  const attendance = useIsOffered("/attendance/students");
  const messages = useIsOffered("/messaging/inbox");
  return (
    <PoliciesPage
      // The principal reads this page in Pantau and still decides on what waits here.
      canApprove={useCanDecide(route, "setting.policy.approve")}
      canPropose={useCanAct(route, "setting.policy.propose")}
      hidden={[
        ...(attendance ? [] : (["attendance"] as const)),
        ...(messages ? [] : (["messages"] as const)),
      ]}
      accountId={useShell().workspace?.accountId}
    />
  );
}

export const Route = createFileRoute("/configuration/policies")({ component: PoliciesRoute });

import { createFileRoute } from "@tanstack/react-router";

import { PoliciesPage } from "~/features/settings";
import { useCanAct, useCanDecide, useIsOffered } from "~/features/shell";
import { useShell } from "~/features/shell/hooks/use-shell";

const route = "/configuration/policies";
const unreleased = ["attendance"] as const;

function PoliciesRoute() {
  return (
    <PoliciesPage
      // The principal reads this page in Pantau and still decides on what waits here.
      canApprove={useCanDecide(route, "setting.policy.approve")}
      canPropose={useCanAct(route, "setting.policy.propose")}
      hidden={useIsOffered("/attendance/students") ? undefined : unreleased}
      accountId={useShell().workspace?.accountId}
    />
  );
}

export const Route = createFileRoute("/configuration/policies")({ component: PoliciesRoute });

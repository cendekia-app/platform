import { createFileRoute } from "@tanstack/react-router";

import { ApprovalsPage } from "~/features/approvals";
import { useCanDecide } from "~/features/shell";
import { useActiveUnit } from "~/hooks";

import { Waiting } from "./-waiting";
import { useApprovalKinds } from "./-waiting-topics";

function ApprovalsRoute() {
  const [unit] = useActiveUnit();
  return (
    <ApprovalsPage
      key={unit}
      unit={unit ?? null}
      kinds={useApprovalKinds()}
      elsewhere={unit && <Waiting unit={unit} />}
      canDecidePolicies={useCanDecide("/configuration/policies", "setting.policy.approve")}
    />
  );
}

export const Route = createFileRoute("/approvals")({ component: ApprovalsRoute });

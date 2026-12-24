import { createFileRoute } from "@tanstack/react-router";
import { useMemo } from "react";

import { ApprovalsPage, type ApprovalKind } from "~/features/approvals";
import { FeeDecisions } from "~/features/fees";
import { useCanDecide } from "~/features/shell";
import { useActiveUnit } from "~/hooks";

import { useFeeAccess } from "./billing/-fee-access";

function ApprovalsRoute() {
  const [unit] = useActiveUnit();
  const fees = useFeeAccess("/billing/fees");
  const payment = useCanDecide("/savings/purpose-payments", "finance.purpose_payment.approve");
  const purpose = useCanDecide("/savings/purposes", "finance.purpose.approve");
  const correction = useCanDecide("/class-savings/history", "finance.correction.approve");
  const kinds = useMemo(
    () => [
      ...(payment ? (["payment"] satisfies ApprovalKind[]) : []),
      ...(purpose ? (["purpose"] satisfies ApprovalKind[]) : []),
      ...(correction ? (["correction"] satisfies ApprovalKind[]) : []),
    ],
    [payment, purpose, correction],
  );
  return (
    <ApprovalsPage
      key={unit}
      unit={unit ?? null}
      kinds={kinds}
      elsewhere={unit && <FeeDecisions unit={unit} can={fees} />}
      canDecidePolicies={useCanDecide("/configuration/policies", "setting.policy.approve")}
    />
  );
}

export const Route = createFileRoute("/approvals")({ component: ApprovalsRoute });

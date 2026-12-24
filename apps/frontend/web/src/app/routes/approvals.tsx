import { m } from "@cendekia/i18n/messages";
import { createFileRoute } from "@tanstack/react-router";
import { useMemo } from "react";

import { WaitingWork } from "~/components/common/waiting-work";
import { ApprovalsPage, type ApprovalKind } from "~/features/approvals";
import { FeeDecisions } from "~/features/fees";
import { incomingTransfers } from "~/features/people";
import { payoutsToDecide } from "~/features/savings-payout";
import { useCanAct, useCanDecide } from "~/features/shell";
import { useActiveUnit } from "~/hooks";

import { useFeeAccess } from "./billing/-fee-access";

function ApprovalsRoute() {
  const [unit] = useActiveUnit();
  const fees = useFeeAccess("/billing/fees");
  const payment = useCanDecide("/savings/purpose-payments", "finance.purpose_payment.approve");
  const purpose = useCanDecide("/savings/purposes", "finance.purpose.approve");
  const correction = useCanDecide("/class-savings/history", "finance.correction.approve");
  const payouts = useCanDecide("/savings/payouts", "finance.payout_batch.approve");
  const transfers = useCanAct("/data-quality/transfers", "people.transfer.accept");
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
      elsewhere={
        unit && (
          <>
            <WaitingWork
              unit={unit}
              title={m.waiting_elsewhere()}
              failed={m.waiting_elsewhere_failed()}
              queryKey={["cash", unit, "payouts", "waiting"]}
              topics={[
                {
                  key: "payouts",
                  shown: payouts,
                  label: m.nav_payouts,
                  to: "/savings/payouts",
                  load: payoutsToDecide,
                },
                {
                  key: "transfers",
                  shown: transfers,
                  label: m.nav_student_transfers,
                  to: "/data-quality/transfers",
                  load: (id) => incomingTransfers(id, "pending"),
                },
              ]}
            />
            <FeeDecisions unit={unit} can={fees} />
          </>
        )
      }
      canDecidePolicies={useCanDecide("/configuration/policies", "setting.policy.approve")}
    />
  );
}

export const Route = createFileRoute("/approvals")({ component: ApprovalsRoute });

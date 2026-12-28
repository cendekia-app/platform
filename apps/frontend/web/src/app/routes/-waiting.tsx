import { m } from "@cendekia/i18n/messages";

import { WaitingWork } from "~/components/common/waiting-work";
import { FeeDecisions } from "~/features/fees";
import { incomingTransfers } from "~/features/people";
import { payoutsToDecide } from "~/features/savings-payout";
import { useCanAct, useCanDecide } from "~/features/shell";
import { openHandovers } from "~/hooks/use-live-handovers";

import { useFeeAccess } from "./billing/-fee-access";

/** What waits for this person on other pages of the unit. Shows nothing when nothing does. */
export function Waiting({ unit }: { unit: string }) {
  const handovers = useCanDecide("/savings/handovers", "finance.handover.count");
  const payouts = useCanDecide("/savings/payouts", "finance.payout_batch.approve");
  const transfers = useCanAct("/data-quality/transfers", "people.transfer.accept");
  return (
    <>
      <WaitingWork
        unit={unit}
        title={m.waiting_elsewhere()}
        failed={m.waiting_elsewhere_failed()}
        queryKey={["cash", unit, "waiting"]}
        topics={[
          {
            key: "handovers",
            shown: handovers,
            label: m.nav_handovers,
            waiting: m.waiting_to_count,
            to: "/savings/handovers",
            load: openHandovers,
          },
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
      <FeeDecisions unit={unit} can={useFeeAccess("/billing/fees")} />
    </>
  );
}

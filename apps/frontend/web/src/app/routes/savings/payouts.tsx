import { createFileRoute } from "@tanstack/react-router";

import { PayoutsPage } from "~/features/savings-payout";
import { useCanDecide, useScopeUnit } from "~/features/shell";

const path = "/savings/payouts";
function PayoutsRoute() {
  const unit = useScopeUnit();
  const can = {
    plan: useCanDecide(path, "finance.payout_batch.create"),
    approve: useCanDecide(path, "finance.payout_batch.approve"),
    cancel: useCanDecide(path, "finance.payout_batch.cancel"),
    close: useCanDecide(path, "finance.payout_batch.close"),
    pay: useCanDecide(path, "finance.payout_line.pay"),
  };
  return <PayoutsPage key={unit} unit={unit} can={can} />;
}
export const Route = createFileRoute("/savings/payouts")({ component: PayoutsRoute });

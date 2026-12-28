import { createFileRoute } from "@tanstack/react-router";

import { useCanAct, useScopeUnit, useIsReleased } from "~/features/shell";
import { RidersPage } from "~/features/transport";
function Riders() {
  const paid = useIsReleased("finance.fees");
  const issue = useCanAct("/billing/invoices", "finance.fee_bill_run.issue");
  const active = useCanAct("/transport/riders", "finance.fee_bill_run.issue");
  return <RidersPage unit={useScopeUnit()} issue={paid && issue && active} />;
}
export const Route = createFileRoute("/transport/riders")({ component: Riders });

import { createFileRoute } from "@tanstack/react-router";

import { RepairsPage } from "~/features/procurement";
import { useCanAct, useScopeUnit, useIsReleased } from "~/features/shell";

const path = "/procurement/repairs";
function RepairsPageRoute() {
  const buying = useIsReleased("procurement.purchasing");
  const request = useCanAct("/procurement/requests", "procurement.request.create");
  const can = {
    report: useCanAct(path, "procurement.repair.create"),
    plan: useCanAct(path, "procurement.maintenance.create"),
    assign: useCanAct(path, "procurement.repair.assign"),
    close: useCanAct(path, "procurement.repair.close"),
    parts: useCanAct(path, "procurement.repair.order") && buying && request,
  };
  return <RepairsPage unit={useScopeUnit()} can={can} />;
}
export const Route = createFileRoute("/procurement/repairs")({ component: RepairsPageRoute });

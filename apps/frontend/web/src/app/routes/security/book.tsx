import { createFileRoute } from "@tanstack/react-router";

import { GateBookPage } from "~/features/security";
import { useCanAct, useCanDecide, useScopeUnit } from "~/features/shell";
import { useShell } from "~/features/shell/hooks/use-shell";

const path = "/security/book";
function Gate() {
  const can = {
    duty: useCanAct(path, "security.duty.create"),
    cancel: useCanAct(path, "security.duty.cancel"),
    visit: useCanAct(path, "security.visit.create"),
    finish: useCanAct(path, "security.visit.finish"),
    incident: useCanAct(path, "security.incident.create"),
    resolve: useCanDecide(path, "security.incident.resolve"),
    leave: useCanAct(path, "security.leave.create"),
    revoke: useCanAct(path, "security.leave.cancel"),
    collect: useCanAct(path, "security.leave.finish"),
    pickup: useCanAct("/preschool/pickup", "preschool.gate_record.create"),
  };
  return <GateBookPage unit={useScopeUnit()} account={useShell().workspace?.accountId} can={can} />;
}
export const Route = createFileRoute("/security/book")({ component: Gate });

import { createFileRoute } from "@tanstack/react-router";

import { useCanAct, useScopeUnit } from "~/features/shell";
import { useShell } from "~/features/shell/hooks/use-shell";
import { RoutesPage } from "~/features/transport";
const path = "/transport/routes";
function Routes() {
  const can = {
    create: useCanAct(path, "transport.shuttle.create"),
    update: useCanAct(path, "transport.shuttle.update"),
    start: useCanAct(path, "transport.trip.start"),
    mark: useCanAct(path, "transport.trip.mark"),
    finish: useCanAct(path, "transport.trip.finish"),
  };
  return <RoutesPage unit={useScopeUnit()} account={useShell().workspace?.accountId} can={can} />;
}
export const Route = createFileRoute("/transport/routes")({ component: Routes });

import { createFileRoute } from "@tanstack/react-router";

import { EventPage } from "~/features/events";
import { useCanAct, useCanDecide, useCanWrite, useScopeUnit } from "~/features/shell";
import { useShell } from "~/features/shell/hooks/use-shell";

const path = "/events/plans";
function Events() {
  const can = {
    create: useCanAct(path, "events.plan.create"),
    edit: useCanAct(path, "events.plan.update"),
    approve: useCanDecide(path, "events.plan.approve"),
    cancel: useCanDecide(path, "events.plan.cancel"),
    task: useCanWrite(path, "events.task.update"),
    book: useCanAct(path, "events.seat.create"),
    withdraw: useCanAct(path, "events.seat.cancel"),
    mark: useCanWrite(path, "events.roll.update"),
    report: useCanAct(path, "events.report.create"),
  };
  return <EventPage unit={useScopeUnit()} account={useShell().workspace?.accountId} can={can} />;
}
export const Route = createFileRoute("/events/plans")({ component: Events });

import { createFileRoute } from "@tanstack/react-router";

import { LeavesPage } from "~/features/boarding";
import { useCanWrite, useScopeUnit } from "~/features/shell";

const path = "/boarding/leave";
function LeaveRoute() {
  const unit = useScopeUnit();
  const can = {
    ask: useCanWrite(path, "boarding.leave.create"),
    decide: useCanWrite(path, "boarding.leave.approve"),
    pass: useCanWrite(path, "boarding.leave.update"),
    cancel: useCanWrite(path, "boarding.leave.cancel"),
    holiday: useCanWrite(path, "boarding.dormitory.update"),
  };
  return <LeavesPage unit={unit} can={can} />;
}
export const Route = createFileRoute("/boarding/leave")({ component: LeaveRoute });

import { createFileRoute } from "@tanstack/react-router";

import { LeavePage } from "~/features/hr";
import { useCanDecide, useCanWrite, useScopeUnit } from "~/features/shell";

const path = "/hris/leave";
function LeaveRoute() {
  const can = {
    all: useCanWrite(path, "hr.leave.approve"),
    record: useCanDecide(path, "hr.leave.create"),
    decide: useCanDecide(path, "hr.leave.approve"),
    rules: useCanDecide(path, "hr.leave_rule.update"),
  };
  return <LeavePage unit={useScopeUnit()} can={can} />;
}
export const Route = createFileRoute("/hris/leave")({ component: LeaveRoute });

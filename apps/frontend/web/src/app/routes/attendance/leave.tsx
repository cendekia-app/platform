import { m } from "@cendekia/i18n/messages";
import { createFileRoute } from "@tanstack/react-router";

import { PickUnit } from "~/components/states/pick-unit";
import { LeavePage } from "~/features/attendance";
import { useScopeUnit } from "~/features/shell";

function LeaveRoute() {
  const unit = useScopeUnit();
  return unit ? (
    <LeavePage key={unit} unit={unit} />
  ) : (
    <PickUnit title={m.nav_absence_requests()} />
  );
}
export const Route = createFileRoute("/attendance/leave")({ component: LeaveRoute });

import { m } from "@cendekia/i18n/messages";
import { createFileRoute } from "@tanstack/react-router";

import { NotFoundScreen } from "~/components/states/not-found-screen";
import { PickUnit } from "~/components/states/pick-unit";
import { GatePage } from "~/features/attendance";
import { useCanDecide, useIsReleased, useScopeUnit } from "~/features/shell";

function GateRoute() {
  const unit = useScopeUnit();
  const manage = useCanDecide("/attendance/devices", "attendance.device.manage");
  const daily = useIsReleased("attendance.daily_register");
  if (!unit) return <PickUnit title={m.nav_kiosks()} />;
  return daily ? <GatePage key={unit} unit={unit} manage={manage} /> : <NotFoundScreen />;
}

export const Route = createFileRoute("/attendance/devices")({ component: GateRoute });

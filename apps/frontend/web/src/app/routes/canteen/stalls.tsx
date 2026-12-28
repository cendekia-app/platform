import { createFileRoute } from "@tanstack/react-router";

import { StallsPage } from "~/features/canteen";
import { useCanWrite, useIsReleased, useReadPermission, useScopeUnit } from "~/features/shell";

const path = "/canteen/stalls";
function StallsRoute() {
  const unit = useScopeUnit();
  const can = {
    manage: useCanWrite(path, "canteen.stall.update"),
    menu: useCanWrite(path, "canteen.menu.update"),
    pay: useCanWrite(path, "canteen.payment.create"),
    // Who reads the month reads every sale; the office does neither.
    sales: useReadPermission("canteen.report.read"),
    outside: useIsReleased("canteen.outside_stalls"),
  };
  return <StallsPage unit={unit} can={can} />;
}
export const Route = createFileRoute("/canteen/stalls")({ component: StallsRoute });

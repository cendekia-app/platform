import { createFileRoute } from "@tanstack/react-router";

import { CardsPage } from "~/features/cards";
import { useCanDecide, useIsReleased, useScopeUnit } from "~/features/shell";

const path = "/people-data/cards";
function CardsRoute() {
  const unit = useScopeUnit();
  const gate = useIsReleased("attendance.devices");
  const daily = useIsReleased("attendance.daily_register");
  const manage = useCanDecide("/attendance/devices", "attendance.device.manage");
  const can = {
    chip: gate && daily && manage,
    print: useCanDecide(path, "people.card.create"),
    replace: useCanDecide(path, "people.card.replace"),
    block: useCanDecide(path, "people.card.block"),
  };
  return <CardsPage key={unit} unit={unit} can={can} />;
}
export const Route = createFileRoute("/people-data/cards")({ component: CardsRoute });

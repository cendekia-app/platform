import { createFileRoute } from "@tanstack/react-router";

import { useCanDecide, useScopeUnit } from "~/features/shell";
import { HoursPage } from "~/features/timetable";

const path = "/institution/hours";
function HoursRoute() {
  const unit = useScopeUnit();
  return (
    <HoursPage key={unit} unit={unit} canSave={useCanDecide(path, "academic.timetable.update")} />
  );
}
export const Route = createFileRoute("/institution/hours")({ component: HoursRoute });

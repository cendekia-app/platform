import { createFileRoute } from "@tanstack/react-router";

import { useCanDecide, useScopeUnit } from "~/features/shell";
import { GroupsPage } from "~/features/timetable";

const path = "/curriculum/groups";
function GroupsRoute() {
  const unit = useScopeUnit();
  return (
    <GroupsPage
      key={unit}
      unit={unit}
      canSave={useCanDecide(path, "academic.pupil_group.update")}
    />
  );
}
export const Route = createFileRoute("/curriculum/groups")({ component: GroupsRoute });

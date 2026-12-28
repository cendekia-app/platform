import { createFileRoute } from "@tanstack/react-router";

import { ClassGroupsPage } from "~/features/master-data";
import { useCanAct, useReadPermission, useScopeUnit } from "~/features/shell";
const path = "/institution/structure";
function StructureRoute() {
  const unit = useScopeUnit();
  const can = {
    create: useCanAct(path, "roster.class_group.create"),
    assign: useCanAct(path, "roster.class_group.assign_homeroom"),
    staff: useReadPermission("people.staff.list"),
  };
  return <ClassGroupsPage key={JSON.stringify([unit, can])} unit={unit} can={can} />;
}
export const Route = createFileRoute("/institution/structure")({ component: StructureRoute });

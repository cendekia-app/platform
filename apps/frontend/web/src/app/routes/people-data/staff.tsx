import { createFileRoute } from "@tanstack/react-router";

import { StaffPage } from "~/features/master-data";
import { useCanAct, useReadPermission, useScopeUnit } from "~/features/shell";
import { useOpenedRecord } from "~/hooks";

const path = "/people-data/staff";
function StaffRoute() {
  const unit = useScopeUnit();
  const opened = useOpenedRecord();
  const can = {
    list: useReadPermission("people.staff.list"),
    read: useReadPermission("people.staff.read"),
    create: useCanAct(path, "people.staff.create"),
    edit: useCanAct(path, "people.staff.update"),
    match: useCanAct(path, "people.staff.match"),
    assign: useCanAct(path, "people.staff_assignment.create"),
    change: useCanAct(path, "people.staff_assignment.update"),
    end: useCanAct(path, "people.staff_assignment.end"),
  };
  return (
    <StaffPage
      key={JSON.stringify([unit, can, opened.key])}
      unit={unit}
      opened={opened}
      can={can}
    />
  );
}
export const Route = createFileRoute("/people-data/staff")({ component: StaffRoute });

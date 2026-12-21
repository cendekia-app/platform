import { createFileRoute } from "@tanstack/react-router";

import { StudentsPage } from "~/features/people";
import { useCanAct, useReadPermission, useScopeUnit } from "~/features/shell";

const path = "/people-data/students";
function StudentsRoute() {
  const unit = useScopeUnit();
  const can = {
    list: useReadPermission("people.student.list"),
    read: useReadPermission("people.student.read"),
    create: useCanAct(path, "people.student.create"),
    edit: useCanAct(path, "people.student.update"),
    classes: useReadPermission("roster.enrolment.read"),
    reveal: useReadPermission("people.student.reveal"),
    transfer: useCanAct(path, "people.student.transfer"),
    graduate: useCanAct(path, "people.student.graduate"),
    withdraw: useCanAct(path, "people.student.withdraw"),
    reinstate: useCanAct(path, "people.student.reinstate"),
  };
  return <StudentsPage key={JSON.stringify([unit, can])} unit={unit} can={can} />;
}
export const Route = createFileRoute("/people-data/students")({ component: StudentsRoute });

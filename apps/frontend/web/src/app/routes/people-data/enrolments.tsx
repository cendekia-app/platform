import { createFileRoute } from "@tanstack/react-router";

import { EnrolmentsPage } from "~/features/enrolments";
import { useCanAct, useReadPermission, useScopeUnit } from "~/features/shell";

const path = "/people-data/enrolments";
function EnrolmentsRoute() {
  const unit = useScopeUnit();
  const read = useReadPermission("roster.enrolment.read");
  const create = useCanAct(path, "roster.enrolment.create");
  const move = useCanAct(path, "roster.enrolment.move");
  const search = useReadPermission("people.student.list");
  return (
    <EnrolmentsPage
      key={JSON.stringify([unit, read, create, move, search])}
      unit={unit}
      read={read}
      create={create && search}
      move={move}
    />
  );
}
export const Route = createFileRoute("/people-data/enrolments")({ component: EnrolmentsRoute });

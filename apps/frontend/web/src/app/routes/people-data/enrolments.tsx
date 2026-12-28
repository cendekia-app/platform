import { createFileRoute, useNavigate } from "@tanstack/react-router";

import { EnrolmentsPage } from "~/features/enrolments";
import { useCanAct, useReadPermission, useScopeUnit } from "~/features/shell";
import { openRecord } from "~/hooks";

const path = "/people-data/enrolments";
function EnrolmentsRoute() {
  const unit = useScopeUnit();
  const read = useReadPermission("roster.enrolment.read");
  const create = useCanAct(path, "roster.enrolment.create");
  const move = useCanAct(path, "roster.enrolment.move");
  const pupil = useReadPermission("people.student.read");
  const navigate = useNavigate();
  const search = useReadPermission("people.student.list");
  return (
    <EnrolmentsPage
      key={JSON.stringify([unit, read, create, move, search])}
      unit={unit}
      read={read}
      create={create && search}
      move={move}
      openPupil={
        unit && pupil
          ? (record) =>
              void navigate({
                to: "/people-data/students",
                search: { unit },
                state: openRecord(record),
              })
          : undefined
      }
    />
  );
}
export const Route = createFileRoute("/people-data/enrolments")({ component: EnrolmentsRoute });

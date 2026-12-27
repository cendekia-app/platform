import { createFileRoute } from "@tanstack/react-router";

import { PupilCards } from "~/features/grading";
import { StudentsPage } from "~/features/people";
import {
  useCanAct,
  useGuardianAccess,
  useIsOffered,
  useReadPermission,
  useScopeUnit,
  useStudentAccounts,
} from "~/features/shell";
import { useOpenedRecord } from "~/hooks";

const path = "/people-data/students";
function StudentsRoute() {
  const unit = useScopeUnit();
  const opened = useOpenedRecord();
  const account = useStudentAccounts(path);
  const can = {
    account,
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
  const offered = useIsOffered("/assessment/report-cards");
  const cards = useReadPermission("grading.report_card.read") && offered;
  const guardians = useGuardianAccess(path);
  return (
    <StudentsPage
      key={JSON.stringify([unit, can, guardians, opened.key])}
      unit={unit}
      opened={opened.id}
      can={can}
      guardians={guardians}
      more={unit && cards ? (student) => <PupilCards unit={unit} student={student} /> : undefined}
    />
  );
}
export const Route = createFileRoute("/people-data/students")({ component: StudentsRoute });

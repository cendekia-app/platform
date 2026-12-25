import { createFileRoute } from "@tanstack/react-router";

import { AssignmentsPage } from "~/features/learning";
import { useCanWrite, useIsReleased, useScopeUnit } from "~/features/shell";

const path = "/lms/assignments";
function AssignmentsRoute() {
  const canWrite = useCanWrite(path, "learning.assignment.update");
  const accounts = useIsReleased("access.student_accounts");
  const screens = useIsReleased("learning.online_work") && accounts;
  return <AssignmentsPage unit={useScopeUnit()} canWrite={canWrite} screens={screens} />;
}
export const Route = createFileRoute("/lms/assignments")({ component: AssignmentsRoute });

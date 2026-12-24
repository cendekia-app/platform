import { createFileRoute } from "@tanstack/react-router";

import { AssignmentsPage } from "~/features/learning";
import { useCanWrite, useScopeUnit } from "~/features/shell";

const path = "/lms/assignments";
function AssignmentsRoute() {
  const canWrite = useCanWrite(path, "learning.assignment.update");
  return <AssignmentsPage unit={useScopeUnit()} canWrite={canWrite} />;
}
export const Route = createFileRoute("/lms/assignments")({ component: AssignmentsRoute });

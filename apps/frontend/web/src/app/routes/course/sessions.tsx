import { createFileRoute } from "@tanstack/react-router";

import { SessionsPage } from "~/features/course";
import { useCanWrite, useScopeUnit } from "~/features/shell";

const path = "/course/sessions";
function SessionsRoute() {
  const unit = useScopeUnit();
  const can = {
    attend: useCanWrite(path, "course.attendance.update"),
    manage: useCanWrite(path, "course.cohort.update"),
  };
  return <SessionsPage unit={unit} can={can} />;
}
export const Route = createFileRoute("/course/sessions")({ component: SessionsRoute });

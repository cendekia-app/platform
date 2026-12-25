import { createFileRoute } from "@tanstack/react-router";

import { CohortsPage } from "~/features/course";
import { useCanWrite, useScopeUnit } from "~/features/shell";

const path = "/course/cohorts";
function CohortsRoute() {
  const unit = useScopeUnit();
  const can = {
    manage: useCanWrite(path, "course.cohort.update"),
    score: useCanWrite(path, "course.score.update"),
    attend: useCanWrite(path, "course.attendance.update"),
    certify: useCanWrite(path, "course.certificate.create"),
    withdraw: useCanWrite(path, "course.certificate.cancel"),
  };
  return <CohortsPage unit={unit} can={can} />;
}
export const Route = createFileRoute("/course/cohorts")({ component: CohortsRoute });

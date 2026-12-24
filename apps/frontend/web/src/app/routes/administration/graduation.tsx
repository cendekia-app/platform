import { createFileRoute } from "@tanstack/react-router";

import { GraduationPage } from "~/features/administration";
import { useCanAct, useCanWrite, useScopeUnit } from "~/features/shell";

const path = "/administration/graduation";
function GraduationRoute() {
  const can = {
    write: useCanWrite(path, "administration.graduation.update"),
    approve: useCanWrite(path, "administration.graduation.approve"),
    record: useCanAct("/people-data/students", "people.student.update"),
  };
  return <GraduationPage unit={useScopeUnit()} can={can} />;
}
export const Route = createFileRoute("/administration/graduation")({ component: GraduationRoute });

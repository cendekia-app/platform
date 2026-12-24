import { createFileRoute } from "@tanstack/react-router";

import { GraduationPage } from "~/features/administration";
import { useCanWrite, useScopeUnit } from "~/features/shell";

const path = "/administration/graduation";
function GraduationRoute() {
  const can = {
    write: useCanWrite(path, "administration.graduation.update"),
    approve: useCanWrite(path, "administration.graduation.approve"),
  };
  return <GraduationPage unit={useScopeUnit()} can={can} />;
}
export const Route = createFileRoute("/administration/graduation")({ component: GraduationRoute });

import { createFileRoute } from "@tanstack/react-router";

import { ProgrammesPage } from "~/features/course";
import { useCanWrite, useScopeUnit } from "~/features/shell";

const path = "/course/programmes";
function ProgrammesRoute() {
  const unit = useScopeUnit();
  const can = {
    manage: useCanWrite(path, "course.programme.update"),
    accredit: useCanWrite(path, "course.accreditation.update"),
  };
  return <ProgrammesPage unit={unit} can={can} />;
}
export const Route = createFileRoute("/course/programmes")({ component: ProgrammesRoute });

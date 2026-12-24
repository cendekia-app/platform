import { createFileRoute } from "@tanstack/react-router";

import { DormitoriesPage } from "~/features/boarding";
import { useCanWrite, useScopeUnit } from "~/features/shell";

const path = "/boarding/dormitories";
function DormitoriesRoute() {
  const unit = useScopeUnit();
  const can = {
    manage: useCanWrite(path, "boarding.dormitory.update"),
    move: useCanWrite(path, "boarding.resident.update"),
  };
  return <DormitoriesPage unit={unit} can={can} />;
}
export const Route = createFileRoute("/boarding/dormitories")({ component: DormitoriesRoute });

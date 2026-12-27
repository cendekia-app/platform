import { createFileRoute } from "@tanstack/react-router";

import { PlanPage } from "~/features/quality";
import { useCanWrite, useScopeUnit } from "~/features/shell";

const path = "/quality/rkas";
function PlanRoute() {
  const can = {
    plan: useCanWrite(path, "quality.grant.update"),
    approve: useCanWrite(path, "quality.grant.approve"),
  };
  return <PlanPage unit={useScopeUnit()} can={can} />;
}
export const Route = createFileRoute("/quality/rkas")({ component: PlanRoute });

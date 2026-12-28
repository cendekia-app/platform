import { createFileRoute } from "@tanstack/react-router";

import { RunsPage } from "~/features/payroll";
import { useCanDecide, useScopeUnit } from "~/features/shell";

const path = "/payroll/runs";
function RunsRoute() {
  const can = {
    prepare: useCanDecide(path, "payroll.run.update"),
    approve: useCanDecide(path, "payroll.run.approve"),
  };
  return <RunsPage unit={useScopeUnit()} can={can} />;
}
export const Route = createFileRoute("/payroll/runs")({ component: RunsRoute });

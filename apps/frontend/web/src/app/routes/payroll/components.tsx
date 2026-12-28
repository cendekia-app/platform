import { createFileRoute } from "@tanstack/react-router";

import { SetupPage } from "~/features/payroll";
import { useCanDecide, useScopeUnit } from "~/features/shell";

const SetupRoute = () => (
  <SetupPage
    unit={useScopeUnit()}
    canEdit={useCanDecide("/payroll/components", "payroll.setup.update")}
  />
);
export const Route = createFileRoute("/payroll/components")({ component: SetupRoute });

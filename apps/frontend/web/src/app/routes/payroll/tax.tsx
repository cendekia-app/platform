import { createFileRoute } from "@tanstack/react-router";

import { TaxPage } from "~/features/payroll";
import { useCanDecide, useScopeUnit } from "~/features/shell";

const TaxRoute = () => (
  <TaxPage unit={useScopeUnit()} canEdit={useCanDecide("/payroll/tax", "payroll.setup.update")} />
);
export const Route = createFileRoute("/payroll/tax")({ component: TaxRoute });

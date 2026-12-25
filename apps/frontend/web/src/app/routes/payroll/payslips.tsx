import { createFileRoute } from "@tanstack/react-router";

import { PayslipsPage } from "~/features/payroll";
import { useAccountIdentity, useScopeUnit } from "~/features/shell";

const PayslipsRoute = () => <PayslipsPage unit={useScopeUnit()} name={useAccountIdentity().name} />;
export const Route = createFileRoute("/payroll/payslips")({ component: PayslipsRoute });

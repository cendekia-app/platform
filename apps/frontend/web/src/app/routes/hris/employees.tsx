import { createFileRoute } from "@tanstack/react-router";

import { EmployeesPage } from "~/features/hr";
import { useCanWrite, useScopeUnit } from "~/features/shell";

const EmployeesRoute = () => (
  <EmployeesPage
    unit={useScopeUnit()}
    canEdit={useCanWrite("/hris/employees", "hr.employee.update")}
  />
);
export const Route = createFileRoute("/hris/employees")({ component: EmployeesRoute });

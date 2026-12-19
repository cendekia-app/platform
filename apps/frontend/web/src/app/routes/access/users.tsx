import { createFileRoute } from "@tanstack/react-router";

import { UsersPage } from "~/features/access";
import { useAccountIdentity, useCanAct } from "~/features/shell";

function UsersRoute() {
  const { roles } = useAccountIdentity();
  const live = useCanAct("/access/users", "access.membership.update");
  const demo = import.meta.env.VITE_API_MOCK === "true";
  // The demo member list is a principal's (its own row is a principal), whatever the demo shell persona is.
  const callerRoles = demo ? ["principal"] : roles.map((role) => role.key);
  return <UsersPage callerRoles={callerRoles} canWrite={demo || live} />;
}
export const Route = createFileRoute("/access/users")({ component: UsersRoute });

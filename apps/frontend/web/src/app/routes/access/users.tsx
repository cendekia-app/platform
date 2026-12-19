import { createFileRoute } from "@tanstack/react-router";

import { UsersPage } from "~/features/access";
import { useAccountIdentity, useCanAct } from "~/features/shell";

function UsersRoute() {
  const { roles } = useAccountIdentity();
  const live = useCanAct("/access/users", "access.membership.update");
  const canWrite = import.meta.env.VITE_API_MOCK === "true" || live;
  return <UsersPage callerRoles={roles.map((role) => role.key)} canWrite={canWrite} />;
}
export const Route = createFileRoute("/access/users")({ component: UsersRoute });

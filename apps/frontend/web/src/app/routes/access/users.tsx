import { createFileRoute } from "@tanstack/react-router";

import { UsersPage } from "~/features/access";
import { useAccountIdentity, useCanAct, useReadPermission } from "~/features/shell";

function UsersRoute() {
  const { roles } = useAccountIdentity();
  const canWrite = useCanAct("/access/users", "access.membership.update");
  const route = "/access/users";
  const accountsAllowed = useReadPermission("auth.account.read");
  const invitesAllowed = useReadPermission("auth.invitation.read");
  const invite = useCanAct(route, "auth.invitation.create");
  const reset = useCanAct(route, "auth.account.reset");
  const enable = useCanAct(route, "auth.account.reactivate");
  const disable = useCanAct(route, "auth.account.deactivate");
  const resend = useCanAct(route, "auth.invitation.resend");
  const revoke = useCanAct(route, "auth.invitation.revoke");
  return (
    <UsersPage
      rights={{ accountsAllowed, invitesAllowed, invite, reset, enable, disable, resend, revoke }}
      callerRoles={roles.map((role) => role.key)}
      canWrite={canWrite}
    />
  );
}
export const Route = createFileRoute("/access/users")({ component: UsersRoute });

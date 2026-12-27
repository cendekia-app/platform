import { createFileRoute } from "@tanstack/react-router";

import { UsersPage } from "~/features/access";
import { useAccountIdentity, useCanAct, useReadPermission } from "~/features/shell";

const demoRights = {
  accountsAllowed: true,
  invitesAllowed: true,
  invite: true,
  reset: true,
  enable: true,
  disable: true,
  resend: true,
  revoke: true,
};

function UsersRoute() {
  const { roles } = useAccountIdentity();
  const live = useCanAct("/access/users", "access.membership.update");
  const route = "/access/users";
  const accountsAllowed = useReadPermission("auth.account.read");
  const invitesAllowed = useReadPermission("auth.invitation.read");
  const invite = useCanAct(route, "auth.invitation.create");
  const reset = useCanAct(route, "auth.account.reset");
  const enable = useCanAct(route, "auth.account.reactivate");
  const disable = useCanAct(route, "auth.account.deactivate");
  const resend = useCanAct(route, "auth.invitation.resend");
  const revoke = useCanAct(route, "auth.invitation.revoke");
  const demo = import.meta.env.VITE_API_MOCK === "true";
  // The demo member list is a principal's (its own row is a principal), whatever the demo shell persona is.
  const callerRoles = demo ? ["principal"] : roles.map((role) => role.key);
  return (
    <UsersPage
      rights={
        demo
          ? demoRights
          : { accountsAllowed, invitesAllowed, invite, reset, enable, disable, resend, revoke }
      }
      callerRoles={callerRoles}
      canWrite={demo || live}
    />
  );
}
export const Route = createFileRoute("/access/users")({ component: UsersRoute });

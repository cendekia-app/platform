import { createFileRoute } from "@tanstack/react-router";

import { AccountDetails } from "~/features/identity";
import { useAccountIdentity } from "~/features/shell";
export const Route = createFileRoute("/my-account/security")({ component: AccountRoute });
function AccountRoute() {
  const { name } = useAccountIdentity();
  return <AccountDetails name={name} security />;
}

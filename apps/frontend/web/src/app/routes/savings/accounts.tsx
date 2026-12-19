import { createFileRoute } from "@tanstack/react-router";

import { AccountsPage } from "~/features/savings-accounts";
import { useAccountIdentity, usePageAccess } from "~/features/shell";
import { useActiveUnit } from "~/hooks";

function SavingsAccountsRoute() {
  const [unit] = useActiveUnit();
  const { roles, name } = useAccountIdentity();
  const { lens, canAct } = usePageAccess("/savings/accounts", "finance.account.update_status");
  const role = roles.some((r) => r.key === "principal")
    ? "principal"
    : roles.some((r) => r.key === "treasurer")
      ? "treasurer"
      : undefined;
  if (lens !== "pantau" && lens !== "kelola") return null;
  return (
    <AccountsPage
      key={JSON.stringify([unit, role, name])}
      role={role}
      actor={name}
      unitId={unit ?? undefined}
      lens={lens}
      canAct={canAct}
    />
  );
}

export const Route = createFileRoute("/savings/accounts")({
  component: SavingsAccountsRoute,
});

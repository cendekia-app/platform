import { createFileRoute } from "@tanstack/react-router";

import { AccountsPage } from "~/features/savings-accounts";
import { useAccountIdentity, useCanAct, usePageAccess } from "~/features/shell";
import { useActiveUnit } from "~/hooks";

function SavingsAccountsRoute() {
  const [unit] = useActiveUnit();
  const { roles, name, permissions } = useAccountIdentity();
  const { lens, canAct } = usePageAccess("/savings/accounts", "finance.account.update_status");
  const role = roles.some((r) => r.key === "principal")
    ? "principal"
    : roles.some((r) => r.key === "treasurer")
      ? "treasurer"
      : undefined;
  const rights = {
    treasurer: roles.some((r) => r.key === "treasurer"),
    principal: roles.some((r) => r.key === "principal"),
    status: canAct,
    issue: useCanAct("/savings/accounts", "finance.savings_card.create"),
    block: useCanAct("/savings/accounts", "finance.savings_card.block"),
    create: useCanAct("/savings/accounts", "finance.account.create"),
    sheet: permissions.includes("finance.card.read"),
    passbook: permissions.includes("finance.passbook.read"),
  };
  if (lens !== "pantau" && lens !== "kelola") return null;
  return (
    <AccountsPage
      key={JSON.stringify([unit, role, name, rights])}
      role={role}
      rights={rights}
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

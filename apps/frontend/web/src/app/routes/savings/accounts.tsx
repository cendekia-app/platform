import { createFileRoute } from "@tanstack/react-router";

import { AccountsPage } from "~/features/savings-accounts";
import { useAccountIdentity, useCanAct, usePageAccess } from "~/features/shell";
import { useActiveUnit } from "~/hooks";
import { useRepositories } from "~/providers/repositories";

function SavingsAccountsRoute() {
  const [unit] = useActiveUnit();
  const { classBalances } = useRepositories();
  const { roles, name, permissions } = useAccountIdentity();
  const { lens, canAct } = usePageAccess("/savings/accounts", "finance.account.update_status");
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
      key={JSON.stringify([unit, name, rights])}
      repository={classBalances}
      rights={rights}
      unitId={unit ?? undefined}
    />
  );
}

export const Route = createFileRoute("/savings/accounts")({
  component: SavingsAccountsRoute,
});

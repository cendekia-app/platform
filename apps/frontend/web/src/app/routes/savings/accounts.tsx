import { createFileRoute } from "@tanstack/react-router";
import { parseAsString, useQueryState } from "nuqs";

import { AccountsPage } from "~/features/savings-accounts";
import { useCanAct } from "~/features/shell";
import { useActiveUnit } from "~/hooks";

function SavingsAccountsRoute() {
  const [unit] = useActiveUnit();
  const [lens] = useQueryState("lens", parseAsString);
  const canAct = useCanAct("/savings/accounts", "finance.account.update_status");
  return (
    <AccountsPage
      key={unit}
      unitId={unit ?? undefined}
      lens={lens === "pantau" ? "pantau" : "kelola"}
      canAct={canAct}
    />
  );
}

export const Route = createFileRoute("/savings/accounts")({
  component: SavingsAccountsRoute,
});

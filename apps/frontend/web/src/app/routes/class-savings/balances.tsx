import { m } from "@cendekia/i18n/messages";
import { createFileRoute } from "@tanstack/react-router";

import { PageMessage } from "~/components/states/page-message";
import { LiveAccounts } from "~/features/savings-accounts";
import { useActiveUnit, useClassScope } from "~/hooks";
import { useRepositories } from "~/providers/repositories";

function ClassRoute() {
  const [unit] = useActiveUnit();
  const { classGroupId } = useClassScope();
  const { classBalances } = useRepositories();
  if (classBalances && unit) {
    return (
      <LiveAccounts repository={classBalances} key={unit + ":" + classGroupId} unitId={unit} />
    );
  }
  return <PageMessage>{m.cs_unavailable()}</PageMessage>;
}
export const Route = createFileRoute("/class-savings/balances")({ component: ClassRoute });

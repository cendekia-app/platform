import { m } from "@cendekia/i18n/messages";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";

import { PageMessage } from "~/components/states/page-message";
import { useActiveUnit, useClassScope } from "~/hooks";
import { useRepositories } from "~/providers/repositories";

import { DepositHistoryPage } from "./deposit-history-page";
export function ClassSavingsPage({
  canCorrect,
  canReadCorrections,
}: {
  canCorrect: boolean;
  canReadCorrections: boolean;
}) {
  const [unit] = useActiveUnit();
  const { depositHistory } = useRepositories();
  const scope = useClassScope();
  const group = scope.resolvedClassGroupId ?? scope.classGroupId;
  if (depositHistory && unit)
    return (
      <DepositHistoryPage
        key={JSON.stringify([unit, group])}
        unit={unit}
        group={group}
        repository={depositHistory}
        canCorrect={canCorrect}
        canReadCorrections={canReadCorrections}
      />
    );
  return (
    <Page>
      <PageHeader title={m.cs_history()} />
      <Block>
        <PageMessage>{m.cs_unavailable()}</PageMessage>
      </Block>
    </Page>
  );
}

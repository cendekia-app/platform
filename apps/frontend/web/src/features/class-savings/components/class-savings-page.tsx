import { m } from "@cendekia/i18n/messages";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { useQuery } from "@tanstack/react-query";

import { PageMessage } from "~/components/states/page-message";
import { useActiveUnit, useClassScope } from "~/hooks";
import { useRepositories } from "~/providers/repositories";

import { ClassHistoryPage } from "./class-history-page";
import { ClassRecapPage } from "./class-recap-page";
import { ClassStudentsPage } from "./class-students-page";
import { DepositHistoryPage } from "./deposit-history-page";

const pages = { balances: ClassStudentsPage, history: ClassHistoryPage, recap: ClassRecapPage };
export function ClassSavingsPage({
  view,
  canExport,
  canDeposit = false,
  canCorrect = false,
  canReadCorrections = false,
}: {
  view: keyof typeof pages;
  canExport: boolean;
  canDeposit?: boolean;
  canCorrect?: boolean;
  canReadCorrections?: boolean;
}) {
  const [unit] = useActiveUnit();
  const { classSavings, depositHistory } = useRepositories();
  const scope = useClassScope();
  const group = scope.resolvedClassGroupId ?? scope.classGroupId;
  const className = scope.chosen ? scope.className : null;
  const { data, isPending, error } = useQuery({
    queryKey: ["class-savings", unit, className],
    queryFn: () => (unit && classSavings ? classSavings.snapshot(unit, className) : null),
  });
  if (view === "history" && depositHistory && unit)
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
  if (error) throw error;
  const Screen = pages[view];
  if (data)
    return (
      <Screen
        key={`${unit}:${className}`}
        data={data}
        canExport={canExport}
        canDeposit={canDeposit}
      />
    );
  return (
    <Page>
      <PageHeader
        title={{ balances: m.cs_balances, history: m.cs_history, recap: m.cs_recap }[view]()}
      />
      <Block>
        <PageMessage>{isPending ? m.cs_loading() : m.cs_unavailable()}</PageMessage>
      </Block>
    </Page>
  );
}

import { m } from "@cendekia/i18n/messages";
import { Card } from "@cendekia/ui/components/card";
import { useQuery } from "@tanstack/react-query";

import { Page, PageHeader } from "~/components/page/page";
import { useActiveUnit, useClassScope } from "~/hooks";
import { useRepositories } from "~/providers/repositories";

import { ClassHistoryPage } from "./class-history-page";
import { ClassRecapPage } from "./class-recap-page";
import { ClassStudentsPage } from "./class-students-page";
import { LiveHistory } from "./live-history";

const pages = { balances: ClassStudentsPage, history: ClassHistoryPage, recap: ClassRecapPage };
export function ClassSavingsPage({
  view,
  canExport,
  canDeposit = false,
}: {
  view: keyof typeof pages;
  canExport: boolean;
  canDeposit?: boolean;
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
      <LiveHistory
        key={JSON.stringify([unit, group])}
        unit={unit}
        group={group}
        repository={depositHistory}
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
      <Card className="p-5 text-sm text-muted-foreground">
        <output>{isPending ? m.cs_loading() : m.cs_unavailable()}</output>
      </Card>
    </Page>
  );
}

import { m } from "@cendekia/i18n/messages";
import { Card } from "@cendekia/ui/components/card";
import { useQuery } from "@tanstack/react-query";

import { Page, PageHeader } from "~/components/page/page";
import { useActiveUnit } from "~/hooks";
import { useRepositories } from "~/providers/repositories";

import { ClassHistoryPage } from "./class-history-page";
import { ClassRecapPage } from "./class-recap-page";
import { ClassStudentsPage } from "./class-students-page";

const pages = { balances: ClassStudentsPage, history: ClassHistoryPage, recap: ClassRecapPage };
export function ClassSavingsPage({
  view,
  canExport,
}: {
  view: keyof typeof pages;
  canExport: boolean;
}) {
  const [unit] = useActiveUnit();
  const { classSavings } = useRepositories();
  const { data, isPending, error } = useQuery({
    queryKey: ["class-savings", unit],
    queryFn: () => (unit && classSavings ? classSavings.snapshot(unit) : null),
  });
  if (error) throw error;
  const Screen = pages[view];
  if (data) return <Screen key={unit} data={data} canExport={canExport} />;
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

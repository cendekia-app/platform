import { m } from "@cendekia/i18n/messages";
import { createFileRoute } from "@tanstack/react-router";

import { Page, PageHeader } from "~/components/page/page";
import { ClassSavingsPage } from "~/features/class-savings";
import { CorrectionList, DepositHistory } from "~/features/savings-requests";
import { useCanAct, useReadPermission } from "~/features/shell";
import { useActiveUnit } from "~/hooks";

function ClassRoute() {
  const canExport = useCanAct("/class-savings/history", "finance.report.export");
  const [unit] = useActiveUnit();
  const create = useCanAct("/class-savings/history", "finance.correction.create");
  const read = useReadPermission("finance.correction.read");
  if (unit && read && import.meta.env.VITE_API_MOCK !== "true")
    return (
      <Page key={unit}>
        <PageHeader title={m.cs_history()} />
        {create && <DepositHistory unit={unit} />}
        <CorrectionList unit={unit} create={create} />
      </Page>
    );
  return <ClassSavingsPage view="history" canExport={canExport} />;
}
export const Route = createFileRoute("/class-savings/history")({ component: ClassRoute });

import type { ClientReport } from "@cendekia/api-client/billing";
import { formatCalendarMonth, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { useState } from "react";

import { RecordList } from "~/components/record-list";
import { forbidden } from "~/lib/console-api";

import { useReportList } from "./hooks/use-reports";
import { ReportDetail } from "./report-detail";
import { MakeReport } from "./report-forms";

export function MonthlyReports({ foundationId }: { foundationId: string }) {
  const pages = useReportList(foundationId);
  const [open, setOpen] = useState<string>();
  const [making, setMaking] = useState(false);
  if (open)
    return <ReportDetail foundationId={foundationId} id={open} back={() => setOpen(undefined)} />;
  return (
    <>
      <RecordList<ClientReport>
        title={m.console_report_title()}
        pages={pages}
        actions={
          !pages.loading &&
          !forbidden(pages.error) && (
            <Button variant="primary" onClick={() => setMaking(true)}>
              {m.console_report_new()}
            </Button>
          )
        }
        columns={[
          { label: m.console_usage_month(), main: true },
          { label: m.console_report_amount(), hide: "@xl" },
          { label: m.console_status(), strong: true },
        ]}
        row={(r) => ({
          key: r.id,
          onClick: () => setOpen(r.id),
          cells: [
            formatCalendarMonth(r.month),
            formatNumber(r.availability / 100) + "%",
            <Badge key="status" tone={r.sentAt ? "success" : "neutral"}>
              {r.sentAt ? m.console_notice_sent() : m.console_report_draft()}
            </Badge>,
          ],
        })}
        empty={{ title: m.console_report_empty(), description: m.console_report_empty_hint() }}
      />
      {making && (
        <MakeReport
          foundationId={foundationId}
          onCreated={setOpen}
          onClose={() => setMaking(false)}
        />
      )}
    </>
  );
}

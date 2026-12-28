import type { GrantReport } from "@cendekia/api-client/quality";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { PaperPlaneTiltIcon } from "@phosphor-icons/react";

import { reportState } from "../model/grant";

/** When the government waits for a report, and what a late one costs (FR-035). */
export function ReportsCard({
  reports,
  onSent,
}: {
  reports: readonly GrantReport[];
  onSent?: (report: GrantReport) => void;
}) {
  return (
    <Card>
      <CardHeader title={m.bos_reports()} icon={<PaperPlaneTiltIcon aria-hidden />} />
      <ul className="divide-y" aria-label={m.bos_reports()}>
        {reports.map((report) => {
          const { title, when, warning, done } = reportState(report);
          return (
            <li
              key={report.stage}
              className="flex flex-wrap items-center gap-3 px-5 py-3.5 text-sm"
            >
              <span className="min-w-48 flex-1">
                <span className="block font-medium">{title}</span>
                {warning && <span className="block text-warning-ink">{warning}</span>}
              </span>
              <Badge tone={done ? "success" : "neutral"}>{when}</Badge>
              {onSent && (
                <Button onClick={() => onSent(report)}>
                  {done ? m.bos_report_unmark() : m.bos_report_mark()}
                </Button>
              )}
            </li>
          );
        })}
      </ul>
    </Card>
  );
}

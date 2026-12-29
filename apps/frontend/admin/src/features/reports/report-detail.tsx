import type { ClientReport } from "@cendekia/api-client/billing";
import { formatCalendarMonth, formatDateTime, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { ListError, ListLoading } from "@cendekia/ui/components/list-state";
import { Notice } from "@cendekia/ui/components/notice";
import { useState } from "react";

import { IncidentMonths, UsageTable } from "~/features/usage/weekly-usage";
import { changeError, consoleError } from "~/lib/console-api";
import { useDirectory } from "~/lib/directory";
import { enteredChannels } from "~/lib/words";

import { useReport, useDownloadReport } from "./hooks/use-reports";
import { drills, RecordDelivery } from "./report-forms";

export function ReportDetail({
  foundationId,
  id,
  back,
}: {
  foundationId: string;
  id: string;
  back: () => void;
}) {
  const query = useReport(foundationId, id);
  return (
    <>
      <div>
        <Button variant="ghost" onClick={back}>
          {m.console_report_back()}
        </Button>
      </div>
      {query.error ? (
        <Card>
          <ListError message={consoleError(query.error)} onRetry={() => void query.refetch()} />
        </Card>
      ) : !query.data ? (
        <Card>
          <ListLoading />
        </Card>
      ) : (
        <FrozenReport report={query.data} />
      )}
    </>
  );
}

function percent(value: number | null) {
  return value === null ? m.console_report_unknown() : formatNumber(value / 100) + "%";
}

function FrozenReport({ report: r }: { report: ClientReport }) {
  const [sending, setSending] = useState(false);
  const { nameOf } = useDirectory();
  const download = useDownloadReport(r);
  const f = r.figures;
  const response = f.medianFirstResponseWorkingMinutes;
  const facts = [
    [m.console_report_amount(), percent(r.availability)],
    [
      m.console_report_backup(),
      m.console_report_days({ count: formatNumber(r.backupDaysSucceeded) }),
    ],
    [m.console_report_drill(), drills[r.restoreDrillOutcome]()],
    [m.console_report_contacts(), formatNumber(f.supportContacts)],
    [
      m.console_report_response(),
      response === null
        ? m.console_report_unknown()
        : m.console_report_minutes({ count: formatNumber(response) }),
    ],
  ] as const;
  return (
    <>
      <Card>
        <CardHeader
          title={formatCalendarMonth(r.month)}
          actions={
            <>
              <Button loading={download.isPending} onClick={() => download.mutate()}>
                {m.console_report_download()}
              </Button>
              {!r.sentAt && (
                <Button variant="primary" onClick={() => setSending(true)}>
                  {m.console_report_sent()}
                </Button>
              )}
            </>
          }
        />
        <p className="px-5 pt-2 pb-5 text-sm text-muted-foreground">
          {r.sentAt && r.sentChannel
            ? m.console_report_delivered({
                channel: enteredChannels[r.sentChannel](),
                time: formatDateTime(r.sentAt),
              })
            : m.console_report_draft()}
        </p>
        {download.error && <Notice tone="danger" title={changeError(download.error)} />}
      </Card>
      <Card>
        <CardHeader title={m.console_report_service()} />
        <dl className="grid gap-4 px-5 pt-3 pb-5 sm:grid-cols-2 lg:grid-cols-3">
          {facts.map(([label, value]) => (
            <div key={label}>
              <dt className="text-sm text-muted-foreground">{label}</dt>
              <dd className="font-medium tabular">{value}</dd>
            </div>
          ))}
        </dl>
      </Card>
      <IncidentMonths months={[f.incidents]} />
      <Card>
        <CardHeader title={m.console_usage_title()} />
        {f.weeks.length ? (
          <UsageTable weeks={f.weeks} />
        ) : (
          <p className="px-5 pt-3 pb-5">{m.console_report_unknown()}</p>
        )}
      </Card>
      <Card>
        <CardHeader title={m.console_report_complete()} />
        <div className="grid gap-3 px-5 pt-3 pb-5">
          {f.completeness.length
            ? f.completeness.map((c) => (
                <div key={c.unitId}>
                  <strong>{nameOf(c.unitId)}</strong>
                  <p>
                    {m.console_report_students()} {percent(c.studentCompleteness)} ·{" "}
                    {m.console_report_groups()} {percent(c.classGroupCompleteness)}
                  </p>
                </div>
              ))
            : m.console_report_unknown()}
        </div>
      </Card>
      <Card>
        <CardHeader title={m.console_report_notes()} />
        <p className="px-5 pt-3 pb-5 break-words whitespace-pre-line">
          {r.notes ?? m.console_report_none()}
        </p>
      </Card>
      {sending && <RecordDelivery report={r} onClose={() => setSending(false)} />}
    </>
  );
}

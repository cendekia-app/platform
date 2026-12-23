import { m } from "@cendekia/i18n/messages";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Badge } from "@cendekia/ui/components/badge";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Cell, Table } from "@cendekia/ui/components/table";
import { ClipboardDocumentListIcon } from "@heroicons/react/24/outline";
import { useMemo } from "react";

import { Money } from "~/components/dashboard/money";
import { ExportMenu } from "~/components/data-transfer/export-menu";

import { useWeeklyReport } from "../hooks/use-reports";
import {
  buildWeeklyReportExportTable,
  countStaffSignals,
  sortWeeklyRows,
} from "../model/reports-model";
import type { WeeklyReportSnapshot, WeeklyStaffRow } from "../model/reports-repository";
import { ReportsState } from "./reports-state";

function weeklyTitle() {
  return m.weekly_report_subject().replace(/^./u, (letter) => letter.toLocaleUpperCase());
}
export interface WeeklyReportPageProps {
  canExport?: boolean;
}

export function WeeklyReportPage({ canExport = false }: WeeklyReportPageProps = {}) {
  const { query } = useWeeklyReport();
  if (!query.data) {
    return (
      <ReportsState
        title={weeklyTitle()}
        unavailableTitle={m.weekly_report_unavailable()}
        unavailableDescription={m.weekly_report_unavailable_hint()}
        query={query}
      />
    );
  }
  return <WeeklyReportView snapshot={query.data} canExport={canExport} />;
}

function WeeklyReportView({
  snapshot,
  canExport,
}: {
  snapshot: WeeklyReportSnapshot;
  canExport: boolean;
}) {
  const rows = useMemo(() => sortWeeklyRows(snapshot.rows), [snapshot.rows]);
  const exportAction = useMemo(
    () =>
      canExport ? (
        <ExportMenu
          subject={m.weekly_report_subject()}
          label={m.reports_download_action()}
          kind="document"
          table={() => buildWeeklyReportExportTable(snapshot)}
        />
      ) : undefined,
    [canExport, snapshot],
  );

  return (
    <Page>
      <PageHeader
        title={weeklyTitle()}
        meta={[snapshot.period, m.weekly_report_generated({ time: snapshot.generatedAt })]}
        actions={exportAction}
      />
      <Block>
        <Card>
          <CardHeader
            {...{ icon: <ClipboardDocumentListIcon /> }}
            title={m.weekly_report_notes_title()}
          />
          <WeeklyStaffTable rows={rows} />

          <dl className="grid gap-3 border-t px-5 py-4 text-sm text-muted-foreground sm:grid-cols-2">
            <div>
              <dt className="font-medium text-foreground">{m.weekly_report_col_reversals()}</dt>
              <dd>{m.weekly_report_desc_reversals()}</dd>
            </div>
            <div>
              <dt className="font-medium text-foreground">{m.weekly_report_col_corrections()}</dt>
              <dd>{m.weekly_report_desc_corrections()}</dd>
            </div>
            <div>
              <dt className="font-medium text-foreground">{m.weekly_report_col_mismatches()}</dt>
              <dd>{m.weekly_report_desc_mismatches()}</dd>
            </div>
            <div>
              <dt className="font-medium text-foreground">{m.weekly_report_col_late()}</dt>
              <dd>{m.weekly_report_desc_late()}</dd>
            </div>
            <div>
              <dt className="font-medium text-foreground">{m.weekly_report_col_pin()}</dt>
              <dd>{m.weekly_report_desc_pin()}</dd>
            </div>
          </dl>
        </Card>
      </Block>
    </Page>
  );
}

function WeeklyStaffTable({ rows }: { rows: readonly WeeklyStaffRow[] }) {
  return (
    <div className="min-w-0">
      <Table
        caption={m.weekly_report_notes_title()}
        columns={[
          { label: m.weekly_report_col_staff() },
          { label: m.weekly_report_col_reversals(), align: "right" },
          { label: m.weekly_report_col_corrections(), align: "right" },
          { label: m.weekly_report_col_mismatches(), align: "right" },
          { label: m.weekly_report_col_late(), align: "right" },
          { label: m.weekly_report_col_pin(), align: "right" },
        ]}
      >
        {rows.map((r) => {
          const signals = countStaffSignals(r);
          return (
            <tr key={r.id}>
              <Cell>
                <div className="flex flex-wrap items-center gap-2 font-medium">
                  <Avatar name={r.staffName} size="xs" aria-hidden />
                  {r.staffName}
                  {signals > 0 && (
                    <Badge tone="warning">
                      {m.weekly_report_signals_badge({ count: signals })}
                    </Badge>
                  )}
                </div>
                <div className="text-muted-foreground">{r.role}</div>
              </Cell>
              <Cell align="right">
                {r.reversals > 0 ? (
                  <span className="inline-flex flex-col items-end">
                    <span>{r.reversals}</span>
                    <span className="text-xs text-muted-foreground">
                      <Money value={r.reversalAmount} />
                    </span>
                  </span>
                ) : (
                  "0"
                )}
              </Cell>
              <Cell align="right">{r.corrections}</Cell>
              <Cell align="right">{r.mismatches}</Cell>
              <Cell align="right">{r.lateHandovers}</Cell>
              <Cell align="right">{r.pinFailures}</Cell>
            </tr>
          );
        })}
      </Table>
    </div>
  );
}

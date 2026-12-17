import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Card, CardHeader, CardTitle } from "@cendekia/ui/components/card";
import { Cell, Table } from "@cendekia/ui/components/table";
import { ClipboardDocumentListIcon } from "@heroicons/react/24/outline";
import { useMemo } from "react";

import { ExportMenu } from "~/components/data-transfer/export-menu";
import { Block, Page, PageHeader } from "~/components/page/page";

import { useWeeklyReport } from "../hooks/use-reports";
import {
  buildWeeklyReportExportTable,
  countStaffSignals,
  sortWeeklyRows,
} from "../model/reports-model";
import type { WeeklyReportSnapshot, WeeklyStaffRow } from "../model/reports-repository";
import { ReportsState } from "./reports-state";

export interface WeeklyReportPageProps {
  canExport?: boolean;
}

export function WeeklyReportPage({ canExport = false }: WeeklyReportPageProps = {}) {
  const { query } = useWeeklyReport();
  if (!query.data) {
    return (
      <ReportsState
        title={m.nav_weekly_report()}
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
        title={m.nav_weekly_report()}
        meta={[snapshot.period, m.weekly_report_generated({ time: snapshot.generatedAt })]}
        actions={exportAction}
      />
      <Block>
        <Card>
          <CardHeader>
            <CardTitle>
              <h2 className="flex items-center gap-2 text-base font-medium">
                <ClipboardDocumentListIcon className="size-5 shrink-0" aria-hidden />
                {m.weekly_report_notes_title()}
              </h2>
            </CardTitle>
          </CardHeader>
          <WeeklyStaffTable rows={rows} />
          <WeeklyStaffMobileList rows={rows} />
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
          </dl>
        </Card>
      </Block>
    </Page>
  );
}

function WeeklyStaffTable({ rows }: { rows: readonly WeeklyStaffRow[] }) {
  return (
    <div className="hidden @3xl:block">
      <Table
        caption={m.weekly_report_notes_title()}
        columns={[
          { label: m.weekly_report_col_staff() },
          { label: m.weekly_report_col_reversals(), align: "right" },
          { label: m.weekly_report_col_corrections(), align: "right" },
          { label: m.weekly_report_col_mismatches(), align: "right" },
          { label: m.weekly_report_col_late(), align: "right" },
        ]}
      >
        {rows.map((r) => {
          const signals = countStaffSignals(r);
          return (
            <tr key={r.id}>
              <Cell>
                <div className="flex flex-wrap items-center gap-2 font-medium">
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
                      {formatRupiah(r.reversalAmount)}
                    </span>
                  </span>
                ) : (
                  "0"
                )}
              </Cell>
              <Cell align="right">{r.corrections}</Cell>
              <Cell align="right">{r.mismatches}</Cell>
              <Cell align="right">{r.lateHandovers}</Cell>
            </tr>
          );
        })}
      </Table>
    </div>
  );
}

function WeeklyStaffMobileList({ rows }: { rows: readonly WeeklyStaffRow[] }) {
  return (
    <ul className="divide-y divide-border px-5 pb-2 text-sm wrap-anywhere @3xl:hidden">
      {rows.map((r) => {
        const signals = countStaffSignals(r);
        return (
          <li key={r.id} className="flex flex-col gap-2 py-3">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div>
                <div className="font-medium">{r.staffName}</div>
                <div className="text-xs text-muted-foreground">{r.role}</div>
              </div>
              {signals > 0 && (
                <Badge tone="warning">{m.weekly_report_signals_badge({ count: signals })}</Badge>
              )}
            </div>
            <dl className="grid grid-cols-2 gap-x-3 gap-y-1 text-xs">
              <dt className="text-muted-foreground">{m.weekly_report_col_reversals()}</dt>
              <dd className="text-right tabular">
                {r.reversals > 0 ? `${r.reversals} (${formatRupiah(r.reversalAmount)})` : "0"}
              </dd>
              <dt className="text-muted-foreground">{m.weekly_report_col_corrections()}</dt>
              <dd className="text-right tabular">{r.corrections}</dd>
              <dt className="text-muted-foreground">{m.weekly_report_col_mismatches()}</dt>
              <dd className="text-right tabular">{r.mismatches}</dd>
              <dt className="text-muted-foreground">{m.weekly_report_col_late()}</dt>
              <dd className="text-right tabular">{r.lateHandovers}</dd>
            </dl>
          </li>
        );
      })}
    </ul>
  );
}

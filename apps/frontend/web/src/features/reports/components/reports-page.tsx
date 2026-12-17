import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { SplitMeter } from "@cendekia/ui/charts/split-meter";
import { Badge } from "@cendekia/ui/components/badge";
import { Card, CardHeader, CardTitle } from "@cendekia/ui/components/card";
import { Progress } from "@cendekia/ui/components/progress";
import { Segmented } from "@cendekia/ui/components/segmented";
import { cn } from "@cendekia/ui/lib/utils";
import {
  BanknotesIcon,
  DocumentTextIcon,
  ShoppingBagIcon,
  TableCellsIcon,
  UsersIcon,
} from "@heroicons/react/24/outline";
import { useMemo, useState } from "react";

import { ExportMenu } from "~/components/data-transfer/export-menu";
import { Block, Page, PageHeader } from "~/components/page/page";

import { useReports } from "../hooks/use-reports";
import {
  buildDailyPreviewExportTable,
  computeDailyExpected,
  computeNetGradeFlow,
  computeParticipationPercent,
  formatSignedRupiah,
} from "../model/reports-model";
import type {
  GradeCashFlow,
  PeriodSummary,
  ReportCatalogItem,
  ReportPeriod,
  ReportsSnapshot,
} from "../model/reports-repository";
import { ReportsState } from "./reports-state";

const CATALOG_ICONS: Record<ReportCatalogItem["id"], typeof BanknotesIcon> = {
  daily: BanknotesIcon,
  class: UsersIcon,
  balance: TableCellsIcon,
  costs: ShoppingBagIcon,
};

export interface ReportsPageProps {
  canExport?: boolean;
}

export function ReportsPage({ canExport = false }: ReportsPageProps = {}) {
  const { query } = useReports();
  if (!query.data) {
    return (
      <ReportsState
        title={m.nav_reports()}
        unavailableTitle={m.reports_unavailable()}
        unavailableDescription={m.reports_unavailable_hint()}
        query={query}
      />
    );
  }
  return <ReportsView snapshot={query.data} canExport={canExport} />;
}

function ReportsView({ snapshot, canExport }: { snapshot: ReportsSnapshot; canExport: boolean }) {
  const [period, setPeriod] = useState<ReportPeriod>("month");
  const summary = snapshot.summaries[period];

  const periodSwitch = useMemo(
    () => (
      <Segmented
        size="sm"
        label={m.reports_period_label()}
        value={period}
        onChange={setPeriod}
        options={[
          { value: "week", label: m.reports_period_week() },
          { value: "month", label: m.reports_period_month() },
        ]}
      />
    ),
    [period],
  );

  return (
    <Page>
      <PageHeader
        title={m.nav_reports()}
        meta={[snapshot.unitLabel, m.reports_updated({ time: snapshot.updatedTime })]}
        actions={periodSwitch}
      />

      <Block>
        <ReportsSummaryStrip summary={summary} />
      </Block>

      <Block className="flex flex-col gap-3">
        <div className="flex items-center justify-between gap-2">
          <h2 className="text-sm font-medium text-muted-foreground">
            {m.reports_download_section()}
          </h2>
          <Badge>{snapshot.items.length}</Badge>
        </div>
        <div className="grid gap-3 @3xl:grid-cols-2 @5xl:grid-cols-4">
          {snapshot.items.map((item) => (
            <ReportCatalogCard
              key={item.id}
              item={item}
              snapshot={snapshot}
              canExport={canExport}
            />
          ))}
        </div>
      </Block>

      <Block className="grid gap-3 @5xl:grid-cols-12">
        <DailyCashPreviewCard snapshot={snapshot} />
        <GradeFlowCard grades={snapshot.gradeFlows} />
      </Block>
    </Page>
  );
}

function ReportsSummaryStrip({ summary }: { summary: PeriodSummary }) {
  const pct = computeParticipationPercent(summary.activeStudents, summary.totalStudents);
  return (
    <div className="grid gap-3 @3xl:grid-cols-3">
      <div className="flex flex-col gap-1 rounded-xl bg-card p-4 shadow-card">
        <span className="text-xs text-muted-foreground">{m.reports_kpi_deposits()}</span>
        <span className="text-xl font-semibold tracking-tight tabular">
          {formatRupiah(summary.deposits)}
        </span>
        <span className="text-xs text-muted-foreground">{summary.depositsFoot}</span>
      </div>
      <div className="flex flex-col gap-1 rounded-xl bg-card p-4 shadow-card">
        <span className="text-xs text-muted-foreground">{m.reports_kpi_withdrawals()}</span>
        <span className="text-xl font-semibold tracking-tight tabular">
          {formatRupiah(summary.withdrawals)}
        </span>
        <span className="text-xs text-muted-foreground">{summary.withdrawalsFoot}</span>
      </div>
      <div className="flex flex-col gap-1.5 rounded-xl bg-card p-4 shadow-card">
        <span className="text-xs text-muted-foreground">{m.reports_kpi_active()}</span>
        <span className="text-xl font-semibold tracking-tight tabular">
          {summary.activeStudents}
          <span className="text-sm text-faint-foreground">/{summary.totalStudents}</span>
        </span>
        <Progress value={pct} aria-label={m.reports_kpi_active()} />
        <span className="text-xs text-muted-foreground">
          {m.reports_kpi_participation({ pct })}
        </span>
      </div>
    </div>
  );
}

function ReportCatalogCard({
  item,
  snapshot,
  canExport,
}: {
  item: ReportCatalogItem;
  snapshot: ReportsSnapshot;
  canExport: boolean;
}) {
  const Icon = CATALOG_ICONS[item.id] ?? DocumentTextIcon;
  return (
    <Card className="flex flex-col">
      <div className="flex flex-1 flex-col gap-3 p-4">
        <div className="flex items-start justify-between gap-2">
          <span className="grid size-9 place-items-center rounded-lg bg-card text-foreground shadow-raised">
            <Icon className="size-4.5" aria-hidden />
          </span>
          <Badge>{item.period}</Badge>
        </div>
        <div className="min-w-0 wrap-anywhere">
          <h3 className="text-base font-medium">{item.title}</h3>
          <p className="mt-1 text-sm text-muted-foreground">{item.description}</p>
        </div>
        <p className="mt-auto text-xs text-faint-foreground">
          {m.reports_updated({ time: item.updatedAt })}
        </p>
      </div>
      {canExport && (
        <div className="border-t px-4 py-3">
          <ExportMenu
            subject={item.title.toLowerCase()}
            label={m.reports_download_action()}
            kind="data"
            table={() => buildDailyPreviewExportTable(snapshot)}
          />
        </div>
      )}
    </Card>
  );
}

function DailyCashPreviewCard({ snapshot }: { snapshot: ReportsSnapshot }) {
  const expected = computeDailyExpected(snapshot.openingBalance, snapshot.dailyLines);
  return (
    <Card className="@5xl:col-span-8">
      <CardHeader>
        <div className="min-w-0 flex-1">
          <CardTitle>
            <h2 className="flex items-center gap-2 text-base font-medium">
              <BanknotesIcon className="size-5 shrink-0" aria-hidden />
              {m.reports_daily_preview_title()}
            </h2>
          </CardTitle>
          <p className="text-xs text-muted-foreground">{snapshot.todayLabel}</p>
        </div>
        {!snapshot.dailyClosed && <Badge tone="warning">{m.reports_daily_not_closed()}</Badge>}
      </CardHeader>
      <dl className="flex flex-col p-2 text-sm">
        <div className="flex flex-wrap items-center gap-3 rounded-md px-2.5 py-2.5 hover:bg-subtle">
          <div className="min-w-0 flex-1">
            <dt className="font-medium">{m.reports_daily_opening()}</dt>
            <dd className="text-xs text-muted-foreground">{snapshot.openingHint}</dd>
          </div>
          <span className="tabular">{formatRupiah(snapshot.openingBalance)}</span>
        </div>
        {snapshot.dailyLines.map((line) => (
          <div
            key={line.key}
            className="flex flex-wrap items-center gap-3 rounded-md px-2.5 py-2.5 hover:bg-subtle"
          >
            <div className="min-w-0 flex-1">
              <dt className="font-medium">{line.label}</dt>
              <dd className="text-xs text-muted-foreground">{line.hint}</dd>
            </div>
            <span className={cn("tabular", line.amount < 0 && "text-muted-foreground")}>
              {formatSignedRupiah(line.amount)}
            </span>
          </div>
        ))}
        <div className="mt-1 flex flex-wrap items-center gap-3 rounded-lg bg-subtle px-2.5 py-3">
          <div className="min-w-0 flex-1">
            <dt className="font-medium">{m.reports_daily_expected()}</dt>
            <dd className="text-xs text-muted-foreground">{m.reports_daily_expected_hint()}</dd>
          </div>
          <span className="text-base font-semibold tabular">{formatRupiah(expected)}</span>
        </div>
      </dl>
    </Card>
  );
}

function GradeFlowCard({ grades }: { grades: readonly GradeCashFlow[] }) {
  const max = Math.max(1, ...grades.map((g) => Math.max(g.deposits, g.spend)));
  const netTotal = computeNetGradeFlow(grades);
  return (
    <Card className="@5xl:col-span-4">
      <CardHeader>
        <CardTitle>
          <h2 className="flex items-center gap-2 text-base font-medium">
            <UsersIcon className="size-5 shrink-0" aria-hidden />
            {m.reports_grade_title()}
          </h2>
        </CardTitle>
      </CardHeader>
      <div className="flex flex-col gap-3.5 p-4">
        {grades.map((g) => (
          <div key={g.grade} className="flex items-center gap-3 text-sm">
            <span className="w-16 shrink-0 text-muted-foreground">{g.grade}</span>
            <div className="flex flex-1 flex-col gap-1">
              <SplitMeter max={max} parts={[{ value: g.deposits, className: "bg-primary" }]} />
              <SplitMeter max={max} parts={[{ value: g.spend, className: "bg-chart-3" }]} />
            </div>
            <span className="w-24 shrink-0 text-right font-medium tabular">
              {formatRupiah(g.deposits - g.spend)}
            </span>
          </div>
        ))}
        <div className="flex flex-wrap items-center gap-4 border-t pt-3 text-xs text-muted-foreground">
          <span className="flex items-center gap-1.5">
            <span className="size-2 rounded-full bg-primary" aria-hidden />
            {m.reports_grade_deposits()}
          </span>
          <span className="flex items-center gap-1.5">
            <span className="size-2 rounded-full bg-chart-3" aria-hidden />
            {m.reports_grade_spend()}
          </span>
          <span className="ml-auto font-medium text-foreground tabular">
            {formatSignedRupiah(netTotal)}
          </span>
        </div>
      </div>
    </Card>
  );
}

import { m } from "@cendekia/i18n/messages";
import { SplitMeter } from "@cendekia/ui/charts/split-meter";
import { Badge } from "@cendekia/ui/components/badge";
import { Card, CardHeader, CardFooter } from "@cendekia/ui/components/card";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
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

import { KpiStrip } from "~/components/common/kpi-strip";
import { ChipLegend } from "~/components/dashboard/chip-legend";
import { Money } from "~/components/dashboard/money";
import { ExportMenu } from "~/components/data-transfer/export-menu";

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
  showSummary?: boolean;
  unitLabel?: string;
}

export function ReportsPage({
  unitLabel,
  showSummary = false,
  canExport = false,
}: ReportsPageProps = {}) {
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
  return (
    <ReportsView
      showSummary={showSummary}
      unitLabel={unitLabel}
      snapshot={query.data}
      canExport={canExport}
    />
  );
}

function ReportsView({
  showSummary,
  snapshot,
  canExport,
  unitLabel,
}: {
  unitLabel?: string;
  showSummary: boolean;
  snapshot: ReportsSnapshot;
  canExport: boolean;
}) {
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
        meta={[
          ...(unitLabel ? [unitLabel] : []),
          m.reports_updated({ time: snapshot.updatedTime }),
        ]}
        actions={showSummary ? periodSwitch : undefined}
      />

      {showSummary && (
        <Block>
          <ReportsSummaryStrip summary={summary} />
        </Block>
      )}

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
  const items = [
    {
      label: m.reports_kpi_deposits(),
      value: <Money value={summary.deposits} size="lg" />,
      foot: <span className="text-xs text-muted-foreground">{summary.depositsFoot}</span>,
    },
    {
      label: m.reports_kpi_withdrawals(),
      value: <Money value={summary.withdrawals} size="lg" />,
      foot: <span className="text-xs text-muted-foreground">{summary.withdrawalsFoot}</span>,
    },
    {
      label: m.reports_kpi_active(),
      value: (
        <span className="text-2xl font-semibold tabular">
          {summary.activeStudents}
          <span className="text-sm text-faint-foreground">/{summary.totalStudents}</span>
        </span>
      ),
      foot: (
        <div className="flex flex-col gap-2 text-xs text-muted-foreground">
          <Progress value={pct} aria-label={m.reports_kpi_active()} />
          {m.reports_kpi_participation({ pct })}
        </div>
      ),
    },
  ];
  return <KpiStrip items={items} />;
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
          <span className="grid size-10 place-items-center rounded-lg bg-card text-foreground shadow-raised">
            <Icon className="size-5" aria-hidden />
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
      {canExport && item.id === "daily" && (
        <CardFooter actions className="mt-auto">
          <ExportMenu
            subject={item.title.toLowerCase()}
            label={m.reports_download_action()}
            kind="data"
            table={() => buildDailyPreviewExportTable(snapshot)}
          />
        </CardFooter>
      )}
    </Card>
  );
}

function DailyCashPreviewCard({ snapshot }: { snapshot: ReportsSnapshot }) {
  const expected = computeDailyExpected(snapshot.openingBalance, snapshot.dailyLines);
  return (
    <Card className="@5xl:col-span-8">
      <CardHeader
        {...{
          icon: <BanknotesIcon />,
          actions: !snapshot.dailyClosed && (
            <Badge tone="warning">{m.reports_daily_not_closed()}</Badge>
          ),
        }}
        title={m.reports_daily_preview_title()}
        description={[snapshot.todayLabel]}
      />
      <dl className="flex flex-col p-2 text-sm">
        <div className="flex flex-wrap items-center gap-3 rounded-md px-2.5 py-2.5 hover:bg-subtle">
          <div className="min-w-0 flex-1">
            <dt className="font-medium">{m.reports_daily_opening()}</dt>
            <dd className="text-xs text-muted-foreground">{snapshot.openingHint}</dd>
          </div>
          <span className="tabular">
            <Money value={snapshot.openingBalance} />
          </span>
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
          <span className="text-base font-semibold tabular">
            <Money value={expected} />
          </span>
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
      <CardHeader {...{ icon: <UsersIcon /> }} title={m.reports_grade_title()} />
      <div className="flex flex-col gap-3.5 p-4">
        {grades.map((g) => (
          <div key={g.grade} className="flex items-center gap-3 text-sm">
            <span className="w-16 shrink-0 text-muted-foreground">{g.grade}</span>
            <div className="flex flex-1 flex-col gap-1">
              <SplitMeter max={max} parts={[{ value: g.deposits, className: "bg-chart-2" }]} />
              <SplitMeter max={max} parts={[{ value: g.spend, className: "bg-chart-3" }]} />
            </div>
            <span className="min-w-24 shrink-0 text-right font-medium tabular">
              <Money value={g.deposits - g.spend} />
            </span>
          </div>
        ))}
        <div className="flex flex-wrap items-center gap-4 border-t pt-3 text-xs text-muted-foreground">
          <ChipLegend
            items={[
              { tone: "blue", label: m.reports_grade_deposits() },
              { tone: "teal", label: m.reports_grade_spend() },
            ]}
          />
          <span className="ml-auto font-medium text-foreground tabular">
            {formatSignedRupiah(netTotal)}
          </span>
        </div>
      </div>
    </Card>
  );
}

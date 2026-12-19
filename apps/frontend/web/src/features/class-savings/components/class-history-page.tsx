import { formatCompact, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { HighlightBars } from "@cendekia/ui/charts/highlight-bars";
import { Badge } from "@cendekia/ui/components/badge";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import {
  ArchiveBoxIcon,
  CalendarDaysIcon,
  ClockIcon,
  ExclamationTriangleIcon,
} from "@heroicons/react/24/outline";
import { useMemo } from "react";

import { DataList } from "~/components/common/data-list";
import { KpiStrip } from "~/components/common/kpi-strip";
import { Money } from "~/components/dashboard/money";
import { ExportMenu } from "~/components/data-transfer/export-menu";
import { Block, Page, PageHeader } from "~/components/page/page";

import { dayLabel, historyTable, monthLabel, statusLabel } from "../model/class-reports";
import type { ClassPageProps } from "../model/class-savings-repository";
import { EnvelopeTrail } from "./envelope-trail";

const archiveIcon = <ArchiveBoxIcon />;
const calendarIcon = <CalendarDaysIcon />;
const clockIcon = <ClockIcon />;
const warningIcon = <ExclamationTriangleIcon />;

export function ClassHistoryPage({ data, canExport }: ClassPageProps) {
  const { history, students } = data;
  const today = history[0];
  const actions = useMemo(
    () =>
      canExport && (
        <ExportMenu
          subject={m.cs_recap()}
          label={m.cs_download_recap()}
          table={() => historyTable(data)}
        />
      ),
    [canExport, data],
  );

  return (
    <Page>
      <PageHeader
        title={m.cs_history()}
        meta={[m.cs_class({ group: data.group }), monthLabel(today.date)]}
        actions={actions}
      />
      <HistoryFigures history={history} />
      <Block className="grid items-start gap-3 @5xl:grid-cols-12">
        <div className="flex min-w-0 flex-col gap-4 @5xl:col-span-8">
          <Card>
            <CardHeader
              icon={calendarIcon}
              title={m.cs_daily()}
              description={monthLabel(today.date, false)}
            />
            <div className="p-4">
              <HighlightBars
                data={history.toReversed().map((h) => ({
                  label: dayLabel(h.date, true),
                  value: h.amount,
                  hint: m.cs_savers({ count: h.savers }),
                }))}
                active={history.length - 1}
                format={(v) => formatRupiah(v)}
                axis={{ ticks: [0, 500000, 1000000, 1500000], format: formatCompact }}
                height={180}
              />
            </div>
          </Card>
          <Card>
            <CardHeader icon={clockIcon} title={m.cs_all()} />
            <DataList
              columns={[
                { label: m.cs_day(), main: true },
                { label: m.cs_envelope(), width: "w-20", hide: "@2xl" },
                { label: m.cs_hour(), width: "w-14", hide: "@xl" },
                { label: m.cs_count(), width: "w-20", align: "right", hide: "@lg" },
                { label: m.cs_status(), width: "w-28" },
                { label: m.cs_amount(), width: "w-28", align: "right", strong: true },
              ]}
              rows={history.map((h) => ({
                key: h.id,
                tone: h.difference ? ("warning" as const) : undefined,
                cells: [
                  <span key="day" className="truncate">
                    {dayLabel(h.date)}
                  </span>,
                  h.id,
                  h.at,
                  h.savers,
                  <Badge key="status" tone={h.posted ? "success" : "info"}>
                    {statusLabel(h)}
                  </Badge>,
                  formatRupiah(h.amount),
                ],
              }))}
            />
          </Card>
        </div>
        <Card className="@5xl:sticky @5xl:top-4 @5xl:col-span-4">
          <CardHeader icon={archiveIcon} title={m.cs_current()} description={today.id} />
          <div className="flex flex-col gap-5 p-5">
            <div>
              <Money value={today.amount} size="xl" />
              <p className="mt-1 text-sm text-muted-foreground">
                {m.cs_participation({ count: today.savers, total: students.length })}
              </p>
            </div>
            <EnvelopeTrail today={today} count={students.length} />
          </div>
        </Card>
      </Block>
    </Page>
  );
}

function HistoryFigures({ history }: { history: ClassPageProps["data"]["history"] }) {
  const total = history.reduce((sum, h) => sum + h.amount, 0);
  const savers = history.reduce((sum, h) => sum + h.savers, 0);
  const differences = history.filter((h) => h.difference > 0);
  const diffFoot = differences.length
    ? m.cs_resolved({
        amount: formatRupiah(differences.reduce((sum, h) => sum + h.difference, 0)),
      })
    : null;

  return (
    <Block>
      <KpiStrip
        items={[
          {
            icon: archiveIcon,
            label: m.cs_total(),
            value: <Money value={total} size="lg" compact />,
            foot: (
              <span className="text-xs text-muted-foreground">
                {m.cs_days({ count: history.length })}
              </span>
            ),
          },
          {
            icon: calendarIcon,
            label: m.cs_average(),
            value: <Money value={Math.round(total / history.length)} size="lg" compact />,
            foot: (
              <span className="text-xs text-muted-foreground">
                {m.cs_daily_savers({ count: Math.round(savers / history.length) })}
              </span>
            ),
          },
          {
            icon: warningIcon,
            label: m.cs_difference(),
            value: (
              <span className="text-2xl font-semibold tabular">
                {differences.length}{" "}
                <span className="text-base font-medium text-muted-foreground">{m.cs_times()}</span>
              </span>
            ),
            foot: diffFoot ? (
              <span className="text-xs text-muted-foreground">{diffFoot}</span>
            ) : undefined,
          },
        ]}
      />
    </Block>
  );
}

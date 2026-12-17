import { formatCompact, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { HighlightBars } from "@cendekia/ui/charts/highlight-bars";
import { Badge } from "@cendekia/ui/components/badge";
import { Card } from "@cendekia/ui/components/card";
import { Facts } from "@cendekia/ui/components/tag";
import {
  ArchiveBoxIcon,
  CalendarDaysIcon,
  ClockIcon,
  ExclamationTriangleIcon,
} from "@heroicons/react/24/outline";
import { useMemo } from "react";

import { Money } from "~/components/dashboard/money";
import { ExportMenu } from "~/components/data-transfer/export-menu";
import { Block, Page, PageHeader } from "~/components/page/page";

import { dayLabel, historyTable, monthLabel, statusLabel } from "../model/class-reports";
import type { ClassPageProps } from "../model/class-savings-repository";
import { EnvelopeTrail } from "./envelope-trail";

function CardHeader({
  icon: Icon,
  title,
  description,
}: {
  icon: typeof ClockIcon;
  title: string;
  description?: string;
}) {
  return (
    <header className="flex min-h-14 flex-wrap items-center gap-3 px-5 pt-5 pb-1">
      <span className="grid size-10 shrink-0 place-items-center rounded-lg bg-card text-foreground shadow-raised">
        <Icon className="size-5" />
      </span>
      <div>
        <h2 className="text-md font-semibold tracking-snug">{title}</h2>
        {description && (
          <div className="truncate text-sm text-muted-foreground">
            <Facts className="mt-0.5">{description}</Facts>
          </div>
        )}
      </div>
    </header>
  );
}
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
          <Card className="flex min-w-0 flex-col overflow-hidden">
            <CardHeader
              icon={CalendarDaysIcon}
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
          <Card className="@container flex min-w-0 flex-col overflow-hidden">
            <CardHeader icon={ClockIcon} title={m.cs_all()} />
            <div className="p-2">
              <table className="w-full text-left text-sm tabular [&_tr>*]:px-2 [&_tr>*]:py-2.5">
                <thead className="border-b text-xs text-muted-foreground [&_th]:font-medium">
                  <tr>
                    <th>{m.cs_day()}</th>
                    <th className="hidden w-20 @2xl:table-cell">{m.cs_envelope()}</th>
                    <th className="hidden w-14 @xl:table-cell">{m.cs_hour()}</th>
                    <th className="hidden w-20 text-right @lg:table-cell">{m.cs_count()}</th>
                    <th className="hidden w-28 @sm:table-cell">{m.cs_status()}</th>
                    <th className="w-28 text-right">{m.cs_amount()}</th>
                  </tr>
                </thead>
                <tbody>
                  {history.map((h) => (
                    <tr
                      key={h.id}
                      className={h.difference ? "bg-warning-soft/60" : "hover:bg-subtle"}
                    >
                      <td className="font-medium">{dayLabel(h.date)}</td>
                      <td className="hidden w-20 @2xl:table-cell">{h.id}</td>
                      <td className="hidden w-14 @xl:table-cell">{h.at}</td>
                      <td className="hidden w-20 text-right @lg:table-cell">{h.savers}</td>
                      <td className="hidden @sm:table-cell">
                        <Badge tone={h.posted ? "success" : "info"}>{statusLabel(h)}</Badge>
                      </td>
                      <td className="text-right font-medium">{formatRupiah(h.amount)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </Card>
        </div>
        <Card className="flex min-w-0 flex-col overflow-hidden @5xl:sticky @5xl:top-4 @5xl:col-span-4">
          <CardHeader icon={ArchiveBoxIcon} title={m.cs_current()} description={today.id} />
          <div className="flex flex-col gap-5 p-4">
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
  const items = [
    {
      icon: ArchiveBoxIcon,
      label: m.cs_total(),
      value: <Money value={total} size="lg" />,
      foot: m.cs_days({ count: history.length }),
    },
    {
      icon: CalendarDaysIcon,
      label: m.cs_average(),
      value: <Money value={Math.round(total / history.length)} size="lg" />,
      foot: m.cs_daily_savers({ count: Math.round(savers / history.length) }),
    },
    {
      icon: ExclamationTriangleIcon,
      label: m.cs_difference(),
      value: (
        <span className="text-2xl font-semibold tabular">
          {differences.length}{" "}
          <span className="text-base font-medium text-muted-foreground">{m.cs_times()}</span>
        </span>
      ),
      foot: differences.length
        ? m.cs_resolved({
            amount: formatRupiah(differences.reduce((sum, h) => sum + h.difference, 0)),
          })
        : null,
    },
  ];
  return (
    <Block className="grid grid-cols-2 gap-3 *:last:odd:col-span-2 @3xl:grid-cols-3 @3xl:*:last:odd:col-span-1">
      {items.map(({ icon: Icon, label, value, foot }) => (
        <Card key={label} className="@container flex min-w-0 flex-col overflow-hidden">
          <div className="flex min-w-0 flex-1 flex-col gap-3 p-4 @3xs:gap-4 @3xs:p-5">
            <span className="grid size-8 shrink-0 place-items-center rounded-lg bg-linear-to-b from-primary/70 to-primary text-white shadow-[inset_0_1px_0_rgb(255_255_255_/_0.35),0_0_0_1px_color-mix(in_oklab,var(--primary)_80%,black),0_6px_14px_-6px_color-mix(in_oklab,var(--primary)_70%,transparent)] @3xs:size-10">
              <Icon className="size-4 @3xs:size-5" />
            </span>
            <div className="flex min-w-0 flex-col gap-1.5">
              <div className="text-sm text-muted-foreground">{label}</div>
              <div>{value}</div>
              <div className="min-w-0">
                <span className="text-xs text-muted-foreground">{foot}</span>
              </div>
            </div>
          </div>
        </Card>
      ))}
    </Block>
  );
}

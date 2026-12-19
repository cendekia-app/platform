import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Card, CardFooter } from "@cendekia/ui/components/card";
import { Segmented } from "@cendekia/ui/components/segmented";
import { TableCellsIcon, UsersIcon } from "@heroicons/react/24/outline";
import { useState, useMemo } from "react";

import { ExportMenu } from "~/components/data-transfer/export-menu";
import { Block, Page, PageHeader, updatedAt } from "~/components/page/page";

import { monthLabel, recapTable, type Period } from "../model/class-reports";
import type { ClassPageProps } from "../model/class-savings-repository";

export function ClassRecapPage({ data, canExport }: ClassPageProps) {
  const [period, setPeriod] = useState<Period>("month");
  const reports = [
    {
      icon: UsersIcon,
      title: m.cs_deposits(),
      desc: m.cs_deposits_desc(),
      frequency: m.cs_weekly(),
      individual: false,
    },
    {
      icon: TableCellsIcon,
      title: m.cs_individual(),
      desc: period === "month" ? m.cs_individual_desc() : m.cs_individual_week(),
      frequency: m.cs_anytime(),
      individual: true,
    },
  ];
  const actions = useMemo(
    () => (
      <Segmented
        label={m.cs_period()}
        value={period}
        onChange={setPeriod}
        options={[
          { value: "week", label: m.cs_week() },
          { value: "month", label: monthLabel(data.history[0].date) },
        ]}
      />
    ),
    [period, data.history],
  );
  return (
    <Page>
      <PageHeader
        title={m.cs_recap()}
        meta={[m.cs_scope(), updatedAt("13.40")]}
        actions={canExport && actions}
      />
      <Block className="flex flex-col gap-3">
        <h2 className="flex items-center gap-2 text-sm font-semibold">
          {canExport ? m.cs_reports() : m.nav_reports()}
          <span className="text-sm font-normal text-faint-foreground tabular">
            {reports.length}
          </span>
        </h2>
        <div className="grid gap-3 @3xl:grid-cols-2 @5xl:grid-cols-4">
          {reports.map(({ icon: Icon, title, desc, frequency, individual }) => (
            <Card key={title} className="flex min-w-0 flex-col overflow-hidden">
              <div className="flex flex-1 flex-col gap-3 p-4">
                <div className="flex items-start justify-between gap-2">
                  <span className="grid size-9 place-items-center rounded-lg bg-card text-foreground shadow-raised [&_svg]:size-4.5">
                    <Icon />
                  </span>
                  <Badge>{frequency}</Badge>
                </div>
                <div>
                  <h3 className="text-base font-medium">{title}</h3>
                  <p className="mt-1 text-sm text-muted-foreground">{desc}</p>
                </div>
                <p className="mt-auto text-xs text-faint-foreground">
                  {updatedAt(m.cs_today() + ", 13.40")}
                </p>
              </div>
              {canExport && (
                <CardFooter>
                  <ExportMenu
                    compact
                    subject={title}
                    label={m.cs_download()}
                    table={() => recapTable(data, period, individual)}
                  />
                </CardFooter>
              )}
            </Card>
          ))}
        </div>
      </Block>
    </Page>
  );
}

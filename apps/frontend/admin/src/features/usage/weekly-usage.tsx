import { getPilotMetrics, type MonthIncidents, type UnitWeek } from "@cendekia/api-client/finance";
import {
  formatDate,
  formatIsoDate,
  formatMonthYear,
  formatNumber,
  formatRupiah,
} from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { ListError, ListLoading } from "@cendekia/ui/components/list-state";
import { Cell, Table } from "@cendekia/ui/components/table";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { consoleError, forbidden, ok, readOptions } from "~/lib/console-api";
import { useDirectory } from "~/lib/directory";

const states = {
  below_target: { tone: "warning", label: m.console_usage_below },
  on_target: { tone: "success", label: m.console_usage_met },
  no_school: { tone: "neutral", label: m.console_usage_holiday },
} as const;

export function WeeklyUsage({ foundationId }: { foundationId: string }) {
  const [offset, setOffset] = useState(0);
  const [today] = useState(() => new Date(formatIsoDate(new Date())));
  const start = new Date(today);
  start.setUTCDate(today.getUTCDate() - ((today.getUTCDay() + 6) % 7) - 21 - offset * 28);
  const date = (days: number) => new Date(start.getTime() + days * 86400000);
  const params = { foundationId, from: formatIsoDate(start), to: formatIsoDate(date(28)) };
  const { data, error, refetch } = useQuery({
    queryKey: ["weekly-usage", params],
    queryFn: () => ok(getPilotMetrics(params, readOptions)),
    retry: false,
  });
  return (
    <>
      <Card>
        <CardHeader
          title={m.console_usage_title()}
          description={`${formatDate(start, { month: "short" })} – ${formatDate(date(27), { month: "short" })}`}
        />
        <div className="flex flex-wrap gap-2 px-4 py-3">
          <Button onClick={() => setOffset(offset + 1)}>{m.console_usage_earlier()}</Button>
          <Button disabled={!offset} onClick={() => setOffset(offset - 1)}>
            {m.console_usage_later()}
          </Button>
        </div>
        {forbidden(error) ? (
          <p className="p-5 text-sm" role="alert">
            {m.console_denied()}
          </p>
        ) : error ? (
          <ListError message={consoleError(error)} onRetry={() => void refetch()} />
        ) : !data ? (
          <ListLoading />
        ) : !data.weeks.length ? (
          <EmptyState title={m.console_usage_empty()} description={m.console_usage_empty_hint()} />
        ) : (
          <UsageTable weeks={data.weeks} />
        )}
      </Card>
      {!error && data && data.months.length > 0 && <IncidentMonths months={data.months} />}
    </>
  );
}

function participation(active: number, total: number, days: number) {
  if (!days) return m.console_usage_holiday();
  if (!total) return m.console_report_unknown();
  return (
    formatNumber(active) +
    " / " +
    formatNumber(total) +
    " (" +
    formatNumber(Math.floor((active * 10000) / total) / 100) +
    "%)"
  );
}

export function UsageTable({ weeks }: { weeks: UnitWeek[] }) {
  const { nameOf } = useDirectory();
  return (
    <>
      <Table
        caption={m.console_usage_title()}
        minWidth="min-w-4xl"
        columns={[
          { label: m.console_unit() },
          { label: m.console_usage_week() },
          { label: m.console_usage_active(), align: "right" },
          { label: m.console_usage_books() },
          { label: m.console_usage_differences(), align: "right" },
          { label: m.console_usage_closed(), align: "right" },
          { label: m.console_usage_amount(), align: "right" },
        ]}
      >
        {weeks.map((w) => {
          const state = states[w.state];
          return (
            <tr key={w.unitId + w.weekStart}>
              <Cell strong>{nameOf(w.unitId)}</Cell>
              <Cell>{formatDate(new Date(w.weekStart), { month: "short" })}</Cell>
              <Cell align="right">
                <div className="grid justify-items-end gap-1">
                  {w.state !== "no_school" && w.treasurersTotal + w.homeroomTotal > 0 && (
                    <strong>{formatNumber(w.activeShare / 100)}%</strong>
                  )}
                  {w.state !== "no_school" && !w.treasurersTotal && !w.homeroomTotal ? (
                    m.console_report_unknown()
                  ) : (
                    <Badge tone={state.tone}>{state.label()}</Badge>
                  )}
                  <span className="text-xs text-muted-foreground tabular">
                    {m.access_role_treasurer()}{" "}
                    {participation(w.treasurersActive, w.treasurersTotal, w.openDays)}
                  </span>
                  <span className="text-xs text-muted-foreground tabular">
                    {m.access_role_homeroom_teacher()}{" "}
                    {participation(w.homeroomActive, w.homeroomTotal, w.openDays)}
                  </span>
                </div>
              </Cell>
              <Cell>
                {w.state === "no_school"
                  ? "–"
                  : w.cleanWeek
                    ? m.console_usage_clean()
                    : m.console_usage_unclean()}
              </Cell>
              <Cell align="right" warn={w.unexplainedDifferences > 0}>
                {formatNumber(w.unexplainedDifferences)}
              </Cell>
              <Cell align="right">
                {w.dailyCloses} / {w.openDays}
              </Cell>
              <Cell align="right">
                <div className="grid justify-items-end gap-1">
                  <span className="whitespace-nowrap">{formatRupiah(w.depositsTotal)}</span>
                  <span className="text-xs text-muted-foreground">
                    {m.console_usage_deposits({ count: formatNumber(w.depositsCount) })}
                  </span>
                </div>
              </Cell>
            </tr>
          );
        })}
      </Table>
      <p className="px-4 pb-4 text-xs text-muted-foreground">{m.console_usage_roles()}</p>
    </>
  );
}

export function IncidentMonths({ months }: { months: MonthIncidents[] }) {
  return (
    <Card>
      <CardHeader title={m.console_usage_incidents()} />
      <Table
        caption={m.console_usage_incidents()}
        minWidth="min-w-md"
        columns={[
          { label: m.console_usage_month() },
          { label: m.console_usage_opened(), align: "right" },
          { label: m.console_usage_overdue(), align: "right" },
          { label: m.console_usage_age(), align: "right" },
        ]}
      >
        {months.map((month) => (
          <tr key={month.month}>
            <Cell strong>{formatMonthYear(new Date(month.month + "-01"))}</Cell>
            <Cell align="right">{formatNumber(month.criticalOpened)}</Cell>
            <Cell align="right" warn={month.criticalOverThreeWorkingDays > 0}>
              {formatNumber(month.criticalOverThreeWorkingDays)}
            </Cell>
            <Cell align="right">{formatNumber(month.maxCriticalAgeWorkingDays)}</Cell>
          </tr>
        ))}
      </Table>
    </Card>
  );
}

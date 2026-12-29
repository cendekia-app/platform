import type { Class, MonthlyReport } from "@cendekia/api-client/attendance";
import { formatCalendarMonth, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { SegmentBar } from "@cendekia/ui/charts/segment-bar";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Progress } from "@cendekia/ui/components/progress";
import { Select } from "@cendekia/ui/components/select";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";

import { monthlyReport } from "../hooks/attendance-api";
import { plainDay, recentMonths, share } from "../model/school-day";

/** One class over one month, with what is missing said apart from what was absent. */
export function MonthPanel({
  unit,
  classes,
  today,
  open,
  onOpen,
}: {
  unit: string;
  classes: readonly Class[];
  today: string;
  open: string | null;
  onOpen: (id: string) => void;
}) {
  const months = recentMonths(today);
  const [month, setMonth] = useState(months[0] ?? "");
  const classGroup = (classes.find(({ id }) => id === open) ?? classes[0])?.id ?? "";
  const query = useQuery({
    queryKey: ["attendance-month", unit, classGroup, month],
    queryFn: () => monthlyReport(unit, classGroup, month),
    enabled: !!classGroup,
  });
  return (
    <>
      <div className="grid grid-cols-2 gap-2 sm:flex">
        <Select
          aria-label={m.presence_pick_class()}
          className="sm:w-40"
          value={classGroup}
          onValueChange={onOpen}
          options={classes.map(({ id, name }) => ({
            value: id,
            label: m.presence_class({ name }),
          }))}
        />
        <Select
          aria-label={m.presence_month()}
          className="sm:w-48"
          value={month}
          onValueChange={setMonth}
          options={months.map((value) => ({ value, label: formatCalendarMonth(value) }))}
        />
      </div>
      {query.data ? (
        <Report data={query.data} />
      ) : (
        <Card>
          <ListState query={query} explain={errorMessage}>
            {() => null}
          </ListState>
        </Card>
      )}
    </>
  );
}

const parts = [
  { key: "hadir", label: m.presence_hadir, className: "bg-chart-1" },
  { key: "sakit", label: m.presence_sakit, className: "bg-chart-2" },
  { key: "izin", label: m.presence_izin, className: "bg-chart-3" },
  { key: "alpa", label: m.presence_unexcused, className: "bg-destructive" },
] as const;

function Report({ data }: { data: MonthlyReport }) {
  return (
    <div className="grid items-start gap-3 @4xl:grid-cols-[3fr_2fr]">
      <Card>
        <CardHeader
          title={m.presence_composition()}
          description={m.presence_period({
            from: Number(data.from.slice(8)),
            through: plainDay(data.through),
          })}
        />
        {data.recorded ? (
          <CardBody className="gap-5">
            <SegmentBar
              size="lg"
              segments={parts.map(({ key, className }) => ({ key, className, value: data[key] }))}
            />
            <dl className="flex flex-col divide-y divide-border text-sm">
              {parts.map(({ key, label, className }) => (
                <div key={key} className="flex items-center gap-3 py-2.5">
                  <span aria-hidden="true" className={`size-2.5 rounded-full ${className}`} />
                  <dt className="flex-1">
                    {label()}
                    {key === "hadir" && data.late > 0 && (
                      <span className="block text-muted-foreground @lg:ml-2 @lg:inline">
                        {m.presence_late_foot({ count: data.late })}
                      </span>
                    )}
                  </dt>
                  <dd className="text-muted-foreground tabular">
                    {m.presence_records({ count: formatNumber(data[key]) })}
                  </dd>
                  <dd className="w-12 text-right font-semibold tabular">
                    {share(data[key], data.recorded)}
                  </dd>
                </div>
              ))}
            </dl>
          </CardBody>
        ) : (
          <EmptyState title={m.presence_month_empty()} />
        )}
      </Card>
      <Card>
        <CardHeader title={m.presence_coverage()} />
        <CardBody className="gap-3 text-sm">
          <p className="text-2xl font-semibold tracking-tight tabular">
            {share(data.recorded, data.expected)}
          </p>
          <Progress
            aria-label={m.presence_coverage()}
            value={data.expected ? Math.floor((data.recorded / data.expected) * 100) : 0}
            tone={data.missing ? "warning" : "primary"}
          />
          <p>
            {m.presence_coverage_line({
              recorded: formatNumber(data.recorded),
              expected: formatNumber(data.expected),
            })}
          </p>
          {data.missing > 0 && (
            <p className="text-muted-foreground">
              {m.presence_coverage_missing({ count: formatNumber(data.missing) })}
            </p>
          )}
          {data.held > 0 && (
            <p className="text-warning-ink">
              {m.presence_coverage_held({ count: formatNumber(data.held) })}
            </p>
          )}
        </CardBody>
      </Card>
    </div>
  );
}

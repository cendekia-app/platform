import type { FoundationMonth, UnitCoverage } from "@cendekia/api-client/attendance";
import { formatCalendarMonth, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Select } from "@cendekia/ui/components/select";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";

import { coverage } from "../hooks/review-api";
import { plainDay, recentMonths, schoolToday, share } from "../model/school-day";

/** How completely each school of the foundation recorded a month. No pupil and no absence appears here. */
export function CoveragePage({ foundation }: { foundation: string }) {
  const months = recentMonths(schoolToday());
  // Last month, the newest one that can be shown.
  const [month, setMonth] = useState(months[1] ?? "");
  const query = useQuery({
    queryKey: ["foundation", foundation, "attendance", month],
    queryFn: () => coverage(foundation, month),
  });
  return (
    <Page>
      <PageHeader title={m.coverage_title()}>
        <p className="text-sm text-muted-foreground">{m.coverage_hint()}</p>
      </PageHeader>
      <Block className="grid gap-3">
        <Select
          aria-label={m.presence_month()}
          className="sm:w-48"
          value={month}
          onValueChange={setMonth}
          options={months.map((value) => ({ value, label: formatCalendarMonth(value) }))}
        />
        <Card>
          <CardHeader title={formatCalendarMonth(month)} />
          <ListState
            query={query}
            explain={errorMessage}
            empty={
              query.data?.items.length === 0 && (
                <EmptyState title={m.coverage_empty()} description={m.coverage_empty_hint()} />
              )
            }
          >
            {(data) => <Units data={data} />}
          </ListState>
        </Card>
      </Block>
    </Page>
  );
}

const states: Record<Exclude<UnitCoverage["coverage"], "released">, () => string> = {
  suppressed: m.coverage_suppressed,
  pending: m.coverage_pending,
  unconfirmed: m.coverage_unconfirmed,
  off: m.coverage_off,
};

const count = (value: number | undefined) => (value === undefined ? "–" : formatNumber(value));

function Units({ data }: { data: FoundationMonth }) {
  return (
    <DataList
      columns={[
        { label: m.coverage_school(), main: true },
        { label: m.coverage_recorded(), width: "w-20", align: "right", strong: true },
        { label: m.presence_empty(), width: "w-28", align: "right", hide: "@xl" },
        { label: m.recap_held_column(), width: "w-28", align: "right", hide: "@xl" },
        { label: m.coverage_expected(), width: "w-28", align: "right", hide: "@2xl" },
      ]}
      rows={data.items.map((unit) => ({
        key: unit.unitId,
        cells: [
          <span key="name" className="flex min-w-0 flex-col gap-1">
            <span className="wrap-anywhere">{unit.unitName}</span>
            {unit.coverage !== "released" && (
              <span className="text-xs text-muted-foreground">
                {unit.coverage === "pending"
                  ? m.coverage_pending_until({ day: plainDay(data.releasedOn) })
                  : states[unit.coverage]()}
              </span>
            )}
          </span>,
          unit.expected === undefined ? "–" : share(unit.recorded ?? 0, unit.expected),
          count(unit.missing),
          count(unit.held),
          count(unit.expected),
        ],
      }))}
    />
  );
}

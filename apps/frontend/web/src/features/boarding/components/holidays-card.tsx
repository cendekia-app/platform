import type { Holiday, ResidentLeaves } from "@cendekia/api-client/boarding";
import { formatIsoDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DataList, type DataColumn } from "@cendekia/ui/components/data-list";
import { HouseLineIcon } from "@phosphor-icons/react";

import { holidaySpan } from "~/lib/boarding-leave";
import { shortPlainDay } from "~/lib/day-text";

import { holidayFigures } from "../model/holidays";

const columns: DataColumn[] = [
  { label: m.hol_name(), main: true },
  { label: m.hol_span(), width: "w-80", hide: "@2xl" },
  { label: m.hol_away_count(), width: "w-28", align: "right", hide: "@xl" },
  { label: m.lvo_status(), width: "w-36", align: "right", strong: true },
];

/** One word on where a holiday stands; pupils who are late come first. */
export function HolidayBadge({
  holiday,
  leaves: { items, today },
}: {
  holiday: Holiday;
  leaves: ResidentLeaves;
}) {
  const { late, stage } = holidayFigures(holiday, items, today);
  if (late > 0)
    return <Badge tone="danger">{m.hol_late_count({ count: formatNumber(late) })}</Badge>;
  if (stage === "ahead")
    return (
      <Badge tone="neutral">
        {m.hol_ahead({ day: shortPlainDay(formatIsoDate(new Date(holiday.from))) })}
      </Badge>
    );
  return stage === "running" ? (
    <Badge tone="info">{m.hol_running()}</Badge>
  ) : (
    <Badge tone="success">{m.hol_over()}</Badge>
  );
}

/** The holidays in which whole dormitories go home, one line each. */
export function HolidaysCard({
  leaves,
  onOpen,
}: {
  leaves: ResidentLeaves;
  onOpen: (holiday: Holiday) => void;
}) {
  return (
    <Card aria-label={m.brd_holiday()}>
      <CardHeader icon={<HouseLineIcon />} title={m.brd_holiday()} />
      <DataList
        columns={columns}
        rows={leaves.holidays.map((holiday) => ({
          key: holiday.id,
          onClick: () => onOpen(holiday),
          cells: [
            <span key="name" className="flex min-w-0 flex-col gap-0.5">
              {holiday.name}
              <span className="font-normal text-muted-foreground @2xl:hidden">
                {holidaySpan(holiday)}
              </span>
            </span>,
            holidaySpan(holiday),
            formatNumber(holidayFigures(holiday, leaves.items, leaves.today).away),
            <HolidayBadge key="standing" holiday={holiday} leaves={leaves} />,
          ],
        }))}
      />
    </Card>
  );
}

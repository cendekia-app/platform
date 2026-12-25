import type { UnitPulse } from "@cendekia/api-client/consolidation";
import { formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { DataList } from "@cendekia/ui/components/data-list";

import type { ExportTable } from "~/lib/spreadsheet";

import { dayText, shareText } from "../model/view";

const none = "–";
const money = (amount: number | undefined) => (amount === undefined ? none : formatRupiah(amount));
const attendance = ({ attendance: day }: UnitPulse) =>
  (day && shareText(day.present, day.counted)) ?? none;

/** The schools on the same few measures. A dash says that a school does not use that part. */
export function SchoolsTable({
  units,
  onOpen,
}: {
  units: readonly UnitPulse[];
  onOpen: (unit: string) => void;
}) {
  return (
    <DataList
      columns={[
        { label: m.foundation_name(), main: true },
        { label: m.dashboard_students(), width: "w-20", align: "right" },
        { label: m.foundation_attendance(), width: "w-24", align: "right" },
        { label: m.foundation_savings(), width: "w-32", align: "right", hide: "@2xl" },
        { label: m.foundation_received(), width: "w-40", align: "right", hide: "@3xl" },
        { label: m.foundation_unpaid(), width: "w-32", align: "right", strong: true },
      ]}
      rows={units.map((unit) => ({
        key: unit.unitId,
        onClick: () => onOpen(unit.unitId),
        cells: [
          <span key="name" className="min-w-0">
            <span className="block wrap-anywhere">{unit.name}</span>
            {unit.unlockedSince && (
              <Badge
                tone="warning"
                className="mt-1 h-auto rounded-md py-1 text-left leading-tight whitespace-normal"
              >
                {m.foundation_cash_open({ day: dayText(unit.unlockedSince) })}
              </Badge>
            )}
          </span>,
          unit.level === "office" ? none : formatNumber(unit.pupils),
          attendance(unit),
          money(unit.savings),
          money(unit.fees?.received),
          money(unit.fees?.unpaid),
        ],
      }))}
    />
  );
}

export const schoolsExport = (units: readonly UnitPulse[]): ExportTable => ({
  header: [
    m.foundation_name(),
    m.dashboard_students(),
    m.foundation_staff(),
    m.foundation_attendance(),
    m.foundation_savings(),
    m.foundation_billed(),
    m.foundation_received(),
    m.foundation_unpaid(),
  ],
  rows: units.map((unit) => [
    unit.name,
    unit.pupils,
    unit.staff,
    unit.attendance ? attendance(unit) : "",
    unit.savings ?? "",
    unit.fees?.billed ?? "",
    unit.fees?.received ?? "",
    unit.fees?.unpaid ?? "",
  ]),
});

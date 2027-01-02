import type { Classes } from "@cendekia/api-client/attendance";
import { formatNumber, formatTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { FingerPrintIcon } from "@heroicons/react/24/outline";

import { openFirst, schoolTotals, share } from "../model/school-day";

function AttendanceSummary({ sum }: { sum: ReturnType<typeof schoolTotals> }) {
  return (
    <Card pad className="gap-4 tabular" sheetClassName="flex-row flex-wrap items-center">
      <div className="flex flex-1 basis-56 flex-wrap items-center gap-3">
        <span className="grid size-10 place-items-center rounded-lg bg-kpi-tile text-white">
          <FingerPrintIcon aria-hidden className="size-5" />
        </span>
        <div>
          <div className="flex flex-wrap items-baseline gap-2">
            <span className="text-sm font-medium">{m.presence_rate()}</span>
            <strong className="text-2xl tracking-tight">{share(sum.present, sum.all)}</strong>
          </div>
          <div className="text-sm text-muted-foreground">
            {m.presence_rate_foot({
              count: formatNumber(sum.present),
              total: formatNumber(sum.all),
            })}
          </div>
        </div>
      </div>
      <dl className="flex flex-1 basis-64 flex-wrap gap-y-2 rounded-lg bg-subtle py-2 text-center">
        {[
          { label: m.presence_sakit(), count: sum.sick },
          { label: m.presence_izin(), count: sum.excused },
          { label: m.presence_alpa(), count: sum.unexcused, warn: sum.unexcused > 0 },
        ].map(({ label, count, warn }) => (
          <div key={label} className="flex-1 basis-20 px-2">
            <dt className="text-sm text-muted-foreground">{label}</dt>
            <dd className={warn ? "font-semibold text-warning-ink" : "font-semibold"}>
              {formatNumber(count)}
            </dd>
          </div>
        ))}
      </dl>
    </Card>
  );
}

/** Every class the person may open on the day; those still to submit come first. */
export function ClassList({
  data,
  overview,
  onOpen,
}: {
  data: Classes;
  overview: boolean;
  onOpen: (id: string) => void;
}) {
  const sum = schoolTotals(data.items);
  return (
    <>
      {overview && sum.all > 0 && <AttendanceSummary sum={sum} />}
      <Card>
        <CardHeader
          title={m.presence_classes()}
          icon={false}
          actions={
            overview &&
            sum.open > 0 && (
              <Badge tone="warning" wrap>
                {m.presence_open_count({ count: formatNumber(sum.open) })}
              </Badge>
            )
          }
        />
        <DataList
          className="[&_button]:min-h-11 [&_button]:flex-wrap @max-2xs:[&>div]:hidden"
          columns={[
            { label: m.presence_pick_class(), main: true },
            { label: m.presence_hadir(), width: "w-20", align: "right" },
            { label: m.presence_telat(), width: "w-16", align: "right", hide: "@2xl" },
            { label: m.presence_sakit(), width: "w-16", align: "right", hide: "@xl" },
            { label: m.presence_izin(), width: "w-16", align: "right", hide: "@xl" },
            { label: m.presence_alpa(), width: "w-16", align: "right", hide: "@xl" },
            { label: m.cs_status(), width: "w-36 max-w-full", align: "right", strong: true },
          ]}
          rows={openFirst(data.items).map(({ id, name, arrived, register: r }) => {
            const time = r && formatTime(new Date(r.submittedAt));
            return {
              key: id,
              onClick: () => onOpen(id),
              cells: [
                <div key="group">
                  {name}
                  {arrived !== undefined && (
                    <span className="block text-sm text-muted-foreground tabular-nums">
                      {m.gate_count({ count: formatNumber(arrived) })}
                    </span>
                  )}
                </div>,
                r ? `${r.hadir} / ${r.hadir + r.sakit + r.izin + r.alpa}` : "–",
                r?.late ?? "–",
                r?.sakit ?? "–",
                r?.izin ?? "–",
                r?.alpa ?? "–",
                time ? (
                  <Badge key="state" tone="success" wrap>
                    {r.corrected ? m.presence_corrected_at({ time }) : time}
                  </Badge>
                ) : (
                  <Badge key="state" tone="warning" wrap>
                    {m.presence_empty()}
                  </Badge>
                ),
              ],
            };
          })}
        />
      </Card>
    </>
  );
}

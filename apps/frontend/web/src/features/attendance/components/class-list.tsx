import type { Classes } from "@cendekia/api-client/attendance";
import { formatNumber, formatTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { FigureStrip } from "@cendekia/ui/components/figure-strip";

import { longDay, openFirst, schoolTotals, share } from "../model/school-day";

/** Every class the person may open on the day; those still to submit come first. */
export function ClassList({
  data,
  day,
  overview,
  onOpen,
}: {
  data: Classes;
  day: string;
  overview: boolean;
  onOpen: (id: string) => void;
}) {
  const sum = schoolTotals(data.items);
  return (
    <>
      {overview && (
        <FigureStrip
          items={[
            {
              label: m.presence_rate(),
              value: share(sum.present, sum.all),
              foot: m.presence_rate_foot({
                count: formatNumber(sum.present),
                total: formatNumber(sum.all),
              }),
            },
            {
              label: m.presence_excused(),
              value: formatNumber(sum.sick + sum.excused),
              foot: m.presence_excused_foot({ sick: sum.sick, excused: sum.excused }),
            },
            {
              label: m.presence_alpa(),
              value: formatNumber(sum.unexcused),
              foot: m.presence_alpa_foot(),
              warn: sum.unexcused > 0,
            },
            {
              label: m.presence_open_classes(),
              value: formatNumber(sum.open),
              foot: m.presence_open_foot({ count: data.items.length }),
              warn: sum.open > 0,
            },
          ]}
        />
      )}
      <Card>
        <CardHeader title={m.presence_classes()} description={longDay(day)} />
        <DataList
          columns={[
            { label: m.presence_pick_class(), main: true },
            { label: m.presence_hadir(), width: "w-20", align: "right" },
            { label: m.presence_telat(), width: "w-16", align: "right", hide: "@2xl" },
            { label: m.presence_sakit(), width: "w-16", align: "right", hide: "@xl" },
            { label: m.presence_izin(), width: "w-16", align: "right", hide: "@xl" },
            { label: m.presence_alpa(), width: "w-16", align: "right", hide: "@xl" },
            { label: m.cs_status(), width: "w-36", align: "right", strong: true },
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
                  <Badge key="state" tone="success">
                    {r.corrected ? m.presence_corrected_at({ time }) : time}
                  </Badge>
                ) : (
                  <Badge key="state" tone="warning">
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

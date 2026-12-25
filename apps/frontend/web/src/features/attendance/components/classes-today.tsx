import { m } from "@cendekia/i18n/messages";
import { TableCellsIcon } from "@heroicons/react/24/outline";
import { useQuery } from "@tanstack/react-query";

import { ChartCard } from "~/components/dashboard/chart-card";
import { MeterList } from "~/components/dashboard/meter-list";

import { classDay } from "../hooks/attendance-api";
import { openFirst, schoolTotals, share } from "../model/school-day";

/** Today per class, those without a register first. Nothing is shown on a day without school. */
export function ClassesToday({ unit }: { unit: string }) {
  const { data } = useQuery({
    queryKey: ["attendance", unit, "classes-today"],
    queryFn: () => classDay(unit, undefined),
  });
  if (data?.calendar !== "open" || data.items.length < 2) return null;
  const { open } = schoolTotals(data.items);
  return (
    <ChartCard
      icon={TableCellsIcon}
      title={m.dashboard_attendance_by_rombel()}
      word={open ? m.dashboard_registers_open({ count: open }) : m.dashboard_registers_done()}
    >
      <div className="max-h-80 overflow-y-auto pr-1">
        <MeterList
          rows={openFirst(data.items).map(({ name, register }) => {
            if (!register)
              return { label: name, value: 0, reading: m.dashboard_register_missing() };
            const { present, all } = schoolTotals([{ id: "", name, register }]);
            return {
              label: name,
              value: all ? (present / all) * 100 : 0,
              reading: share(present, all),
            };
          })}
        />
      </div>
    </ChartCard>
  );
}

import type { StaffLeave } from "@cendekia/api-client/hr";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { DataList } from "@cendekia/ui/components/data-list";

import { daysText, kindLabel, stateLabel, stateTone } from "../model/leave";
import { period } from "../model/period";

/** Requests for leave. A list of one person leaves out the name. */
export function LeaveList({
  items,
  named,
  onOpen,
}: {
  items: readonly StaffLeave[];
  named?: boolean;
  onOpen: (leave: StaffLeave) => void;
}) {
  return (
    <DataList
      columns={[
        { label: named ? m.hr_name() : m.hr_kind(), main: true },
        { label: m.hr_period(), width: "w-72", hide: "@3xl" },
        { label: m.hr_length(), width: "w-36", hide: "@3xl" },
        { label: m.hr_state(), width: "w-32", strong: true },
      ]}
      rows={items.map((one) => {
        const dates = period(one.startsOn, one.endsOn);
        return {
          key: one.id,
          onClick: () => onOpen(one),
          cells: [
            <span key="who" className="flex min-w-0 flex-col">
              {named ? one.name : kindLabel[one.kind]()}
              {named && (
                <span className="font-normal text-muted-foreground">{kindLabel[one.kind]()}</span>
              )}
              <span className="font-normal text-muted-foreground @3xl:hidden">{dates}</span>
            </span>,
            dates,
            daysText(one.days),
            <Badge key="state" tone={stateTone[one.state]}>
              {stateLabel[one.state]()}
            </Badge>,
          ],
        };
      })}
    />
  );
}

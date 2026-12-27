import type { FeeHandover } from "@cendekia/api-client/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { NameCell, type DataColumn } from "@cendekia/ui/components/data-list";
import { useState } from "react";

import { handovers } from "../hooks/fees-api";
import type { Access } from "../model/access";
import { shortDay } from "../model/periods";
import { handoverStates, streams } from "../model/words";
import { FeeList, useListView, useRefresh } from "./fee-list";
import { HandoverSheet } from "./handover-sheet";

type View = "open" | "disputed" | "all";
const columns: DataColumn[] = [
  { label: m.fee_officer(), main: true },
  { label: m.fee_stream(), width: "w-32", hide: "@2xl" },
  { label: m.fee_date(), width: "w-28", hide: "@xl" },
  { label: m.fee_status(), width: "w-40", hide: "@md" },
  { label: m.fee_amount(), width: "w-28", align: "right", strong: true },
];

export function HandoversPanel({
  unit,
  can,
  staffId,
}: {
  unit: string;
  can: Access;
  staffId: string | null;
}) {
  const list = useListView<View>("open");
  const refresh = useRefresh(unit);
  const [opened, setOpened] = useState<FeeHandover>();
  return (
    <>
      <FeeList<FeeHandover, View>
        name="handovers"
        unit={unit}
        list={list}
        load={(view, cursor) => handovers(unit, view === "all" ? undefined : view, cursor)}
        viewLabel={m.fee_status()}
        views={[
          { value: "open", label: can.count ? m.fee_handovers_pending() : m.fee_handover_open() },
          { value: "disputed", label: m.fee_handovers_disputed() },
          { value: "all", label: m.fee_all() },
        ]}
        columns={columns}
        row={(row) => {
          const amount = row.status === "open" ? row.expectedAmount : row.countedAmount;
          return {
            key: row.id,
            onClick: () => setOpened(row),
            cells: [
              <NameCell key="who" name={row.holderName} size="sm" />,
              streams[row.stream](),
              shortDay(row.businessDate),
              <Badge key="status" tone={handoverStates[row.status].tone}>
                {handoverStates[row.status].label()}
              </Badge>,
              amount === undefined ? "–" : formatRupiah(amount),
            ],
          };
        }}
        empty={{
          title:
            list.view === "open"
              ? m.fee_handovers_none_open()
              : list.view === "disputed"
                ? m.fee_handovers_none_disputed()
                : m.fee_handovers_none(),
        }}
      />
      {opened && (
        <HandoverSheet
          unit={unit}
          row={opened}
          can={can}
          // Until we know who is signed in, nobody is offered a count.
          own={!staffId || opened.holderStaffId === staffId}
          onChanged={(row) => {
            setOpened(row);
            refresh();
          }}
          onClose={() => setOpened(undefined)}
        />
      )}
    </>
  );
}

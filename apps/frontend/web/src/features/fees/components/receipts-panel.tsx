import type { FeeReceipt } from "@cendekia/api-client/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import type { DataColumn } from "@cendekia/ui/components/data-list";
import { Select } from "@cendekia/ui/components/select";
import { useState, type ReactNode } from "react";

import { receipts } from "../hooks/fees-api";
import type { Access } from "../model/access";
import { shortDay } from "../model/periods";
import { channels, options, receiptKinds } from "../model/words";
import { FeeList, useListView } from "./fee-list";
import { ReceiptSheet } from "./receipt-sheet";

type Kind = FeeReceipt["kind"];
const columns: DataColumn[] = [
  { label: m.fee_student(), main: true },
  { label: m.fee_receipt_number(), width: "w-36", hide: "@2xl" },
  { label: m.fee_receipt_date(), width: "w-28", hide: "@xl" },
  { label: m.fee_channel(), width: "w-36", hide: "@3xl" },
  { label: m.fee_amount(), width: "w-28", align: "right", strong: true },
];
const feeKinds: Kind[] = ["payment", "payment_reversal", "invoice_credit", "payment_refund"];
const giftKinds: Kind[] = ["contribution", "contribution_reversal"];

/** Issued receipts, the newest first. Contributions keep a list of their own: they name no pupil. */
export function ReceiptsPanel({
  unit,
  can,
  gifts,
  actions,
}: {
  unit: string;
  can: Access;
  gifts?: boolean;
  actions?: ReactNode;
}) {
  const kinds = gifts ? giftKinds : feeKinds;
  const list = useListView<Kind>(gifts ? "contribution" : "payment");
  const [opened, setOpened] = useState<string>();
  return (
    <>
      <FeeList<FeeReceipt, Kind>
        name="receipts"
        unit={unit}
        list={list}
        load={(kind, cursor) => receipts(unit, kind, cursor)}
        viewLabel={m.fee_receipts_kind()}
        views={[]}
        filters={
          <Select
            aria-label={m.fee_receipts_kind()}
            className="w-52"
            value={list.view}
            onValueChange={(kind) => list.show(kind as Kind)}
            options={options(receiptKinds, kinds)}
          />
        }
        actions={actions}
        columns={columns.map((column, index) =>
          index === 0 && gifts ? { ...column, label: m.fee_receipt_contribution() } : column,
        )}
        row={(row) => ({
          key: row.id,
          onClick: () => setOpened(row.id),
          cells: [
            <span key="who" className="flex min-w-0 flex-col gap-0.5">
              <span className="flex min-w-0 items-center gap-2">
                <span className="truncate">{row.studentDisplay ?? receiptKinds[row.kind]()}</span>
                {row.reversed && <Badge tone="neutral">{m.fee_receipt_reversed()}</Badge>}
              </span>
              <span className="truncate text-xs font-normal text-muted-foreground @2xl:hidden">
                {row.number}
              </span>
            </span>,
            row.number,
            shortDay(row.receivedOn ?? row.issuedOn),
            row.channel ? channels[row.channel]() : "–",
            formatRupiah(row.amount),
          ],
        })}
        empty={{
          title: gifts ? m.fee_contribution_none() : m.fee_receipts_none(),
          description: gifts && can.contribute ? m.fee_contribution_none_next() : undefined,
        }}
      />
      {opened && (
        <ReceiptSheet unit={unit} id={opened} can={can} onClose={() => setOpened(undefined)} />
      )}
    </>
  );
}

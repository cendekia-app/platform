import type { FeeInvoice, ListFeeInvoicesParams } from "@cendekia/api-client/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import type { DataColumn } from "@cendekia/ui/components/data-list";
import { Select } from "@cendekia/ui/components/select";
import { PlusIcon } from "@heroicons/react/20/solid";
import { useState } from "react";

import { invoices } from "../hooks/fees-api";
import type { Access } from "../model/access";
import { shortDay } from "../model/periods";
import { kinds, options } from "../model/words";
import { EarlySheet } from "./early-sheet";
import { FeeList, useListView, useRefresh } from "./fee-list";
import { InvoiceBadge } from "./invoice-badge";
import { InvoiceSheet } from "./invoice-sheet";
import { IssueSheet } from "./issue-sheet";

type View = "owing" | "overdue" | "paid" | "all";
const filters: Record<View, ListFeeInvoicesParams> = {
  owing: { owing: "any" },
  overdue: { owing: "overdue" },
  paid: { status: "paid" },
  all: {},
};
const empty: Record<View, () => string> = {
  owing: m.fee_none_owing,
  overdue: m.fee_none_overdue,
  paid: m.fee_none_settled,
  all: m.fee_none_all,
};
const columns: DataColumn[] = [
  { label: m.fee_student(), main: true },
  { label: m.fee_due(), width: "w-28", hide: "@2xl" },
  { label: m.fee_status(), width: "w-36", hide: "@xl" },
  { label: m.fee_left(), width: "w-28", align: "right", strong: true },
];
const anyKind = "any";

/** Every bill the school has issued, and the way to issue the next ones. */
export function InvoicesPanel({
  unit,
  can,
  only,
}: {
  unit: string;
  can: Access;
  /** Shows one view without the tabs, for a page about late bills. */
  only?: View;
}) {
  const list = useListView<View>(only ?? "owing");
  const refresh = useRefresh(unit);
  const [kind, setKind] = useState<FeeInvoice["kind"]>();
  const [sheet, setSheet] = useState<"issue" | "early">();
  const [opened, setOpened] = useState<string>();
  const issued = () => {
    setSheet(undefined);
    list.restart();
    refresh();
  };
  return (
    <>
      <FeeList<FeeInvoice, View>
        name="invoices"
        unit={unit}
        list={list}
        filter={kind}
        load={(view, cursor) => invoices(unit, { ...filters[view], kind, cursor })}
        viewLabel={m.fee_status()}
        views={
          only
            ? []
            : [
                { value: "owing", label: m.fee_owing() },
                { value: "overdue", label: m.fee_overdue() },
                { value: "paid", label: m.fee_settled() },
                { value: "all", label: m.fee_all() },
              ]
        }
        filters={
          <Select
            aria-label={m.fee_filter_kind()}
            className="w-44"
            value={kind ?? anyKind}
            onValueChange={(value) => {
              setKind(value === anyKind ? undefined : (value as FeeInvoice["kind"]));
              list.restart();
            }}
            options={[{ value: anyKind, label: m.fee_any_kind() }, ...options(kinds)]}
          />
        }
        actions={
          can.issue &&
          !only && (
            <>
              <Button onClick={() => setSheet("early")}>{m.fee_early_issue()}</Button>
              <Button variant="primary" onClick={() => setSheet("issue")}>
                <PlusIcon aria-hidden className="@max-lg:hidden" />
                {m.fee_invoice_issue()}
              </Button>
            </>
          )
        }
        columns={columns}
        row={(bill) => ({
          key: bill.id,
          onClick: () => setOpened(bill.id),
          cells: [
            <span key="who" className="flex min-w-0 flex-col gap-0.5">
              <span className="truncate">{bill.studentDisplay}</span>
              <span className="truncate text-xs font-normal text-muted-foreground">
                {bill.title}
              </span>
              {bill.overdueDays > 0 && bill.balance > 0 && (
                <span className="text-xs font-medium text-warning-ink @xl:hidden">
                  {m.fee_days_late({ days: bill.overdueDays })}
                </span>
              )}
            </span>,
            shortDay(bill.dueOn),
            <InvoiceBadge key="status" bill={bill} />,
            formatRupiah(bill.balance),
          ],
        })}
        empty={{
          title: empty[list.view](),
          description: can.issue && list.view === "all" ? m.fee_none_next() : undefined,
        }}
      />
      {sheet === "issue" && (
        <IssueSheet unit={unit} onIssued={issued} onClose={() => setSheet(undefined)} />
      )}
      {sheet === "early" && (
        <EarlySheet unit={unit} onIssued={issued} onClose={() => setSheet(undefined)} />
      )}
      {opened && (
        <InvoiceSheet unit={unit} id={opened} can={can} onClose={() => setOpened(undefined)} />
      )}
    </>
  );
}

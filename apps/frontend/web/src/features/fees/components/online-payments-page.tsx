import type { GatewayPayment } from "@cendekia/api-client/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import type { DataColumn } from "@cendekia/ui/components/data-list";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { useMemo } from "react";

import { allPages } from "~/api/all-pages";
import { ExportMenu } from "~/components/data-transfer/export-menu";
import { PageMessage } from "~/components/states/page-message";
import { momentText } from "~/lib/day-text";

import { gatewayPayments } from "../hooks/fees-api";
import { FeeList, useListView } from "./fee-list";
import { PrintButton } from "./print-button";

const reasons = {
  applied: m.fee_online_ok,
  excess: m.fee_online_excess,
  unavailable: m.fee_online_unavailable,
  expired: m.fee_online_late,
  duplicate: m.fee_online_duplicate,
  amount: m.fee_online_mismatch,
  settled: m.fee_online_settled,
  changed: m.fee_online_changed,
};
const method = (line: GatewayPayment) =>
  line.channel === "va" ? m.fee_online_va() : m.fee_online_qr();
const result = (line: GatewayPayment) =>
  line.disputed ? m.fee_online_difference() : reasons[line.reason]();
const columns: DataColumn[] = [
  { label: m.fee_paid_how(), main: true },
  { label: m.fee_online_amount(), width: "w-40", hide: "@md", align: "right", strong: true },
  { label: m.fee_online_applied(), width: "w-36", hide: "@3xl", align: "right" },
  { label: m.fee_online_held(), width: "w-36", hide: "@3xl", align: "right" },
];
function paymentRow(unit: string, receipt: boolean, line: GatewayPayment) {
  const badge = (
    <Badge tone={line.disputed ? "danger" : line.held ? "warning" : "success"}>
      {result(line)}
    </Badge>
  );
  return {
    key: line.id,
    cells: [
      <div key="method" className="flex min-w-0 flex-col items-start gap-1 whitespace-normal">
        <span>{method(line)}</span>
        <span className="text-xs font-normal text-muted-foreground">
          {momentText(line.receivedAt)}
        </span>
        {badge}
        <span className="tabular-nums @md:hidden">
          {m.fee_online_amount()} {formatRupiah(line.amount)}
        </span>
        <span className="font-normal tabular-nums @3xl:hidden">
          {m.fee_online_applied()} {formatRupiah(line.applied)}
        </span>
        {line.held > 0 && (
          <span className="font-normal tabular-nums @3xl:hidden">
            {m.fee_online_held()} {formatRupiah(line.held)}
          </span>
        )}
        {receipt && line.receiptId && <PrintButton unit={unit} id={line.receiptId} />}
      </div>,
      formatRupiah(line.amount),
      formatRupiah(line.applied),
      formatRupiah(line.held),
    ],
  };
}
type View = "all" | "held";

async function paymentTable(unit: string, held: boolean) {
  const items = await allPages((cursor) => gatewayPayments(unit, held, cursor));
  return {
    header: [
      m.fee_received_on(),
      m.fee_paid_how(),
      m.fee_online_reason(),
      m.fee_online_amount(),
      m.fee_online_applied(),
      m.fee_online_held(),
    ],
    rows: items.map((line) => [
      momentText(line.receivedAt),
      method(line),
      result(line),
      line.amount,
      line.applied,
      line.held,
    ]),
    text: [0, 1, 2],
  };
}

export function OnlinePaymentsPage({ unit, receipt }: { unit: string | null; receipt: boolean }) {
  const list = useListView<View>("all");
  const held = list.view === "held";
  const actions = useMemo(
    () =>
      unit && (
        <ExportMenu
          subject={m.fee_online_title()}
          filtered={held}
          table={(filtered) => paymentTable(unit, filtered && held)}
        />
      ),
    [unit, held],
  );
  if (!unit) return <PageMessage>{m.fee_choose()}</PageMessage>;
  return (
    <Page>
      <PageHeader title={m.fee_online_title()} actions={actions} />
      <Block>
        <FeeList<GatewayPayment, View>
          name="online"
          unit={unit}
          list={list}
          load={(view, cursor) => gatewayPayments(unit, view === "held", cursor)}
          views={[
            { value: "all", label: m.fee_statement_all() },
            { value: "held", label: m.fee_online_held() },
          ]}
          viewLabel={m.fee_online_reason()}
          columns={columns}
          row={(line) => paymentRow(unit, receipt, line)}
          empty={{ title: held ? m.fee_online_no_pending() : m.fee_online_no_credits() }}
        />
      </Block>
    </Page>
  );
}

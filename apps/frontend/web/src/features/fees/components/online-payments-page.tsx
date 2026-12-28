import type { GatewayPayment } from "@cendekia/api-client/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import type { DataColumn } from "@cendekia/ui/components/data-list";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Tabs, TabsList, TabsContent, TabsTrigger } from "@cendekia/ui/components/tabs";
import { useMemo, useState } from "react";

import { allPages } from "~/api/all-pages";
import { ExportMenu } from "~/components/data-transfer/export-menu";
import { PageMessage } from "~/components/states/page-message";
import { momentText } from "~/lib/day-text";

import { gatewayPayments } from "../hooks/fees-api";
import { FeeList, useListView } from "./fee-list";
import { GatewayChecksPanel, gatewayCheckTable } from "./gateway-checks-panel";
import { channelName } from "./gateway-labels";
import { PrintButton } from "./print-button";
import { RefundForm } from "./refund-form";
import { RefundsPanel, refundTable } from "./refunds-panel";
import { SettlementsPanel, settlementTable } from "./settlements-panel";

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
const result = (line: GatewayPayment) =>
  line.disputed ? m.fee_online_difference() : reasons[line.reason]();
const columns: DataColumn[] = [
  { label: m.fee_paid_how(), main: true },
  { label: m.fee_online_amount(), width: "w-40", hide: "@md", align: "right", strong: true },
  { label: m.fee_online_applied(), width: "w-36", hide: "@3xl", align: "right" },
  { label: m.fee_online_held(), width: "w-36", hide: "@3xl", align: "right" },
];
function paymentRow(
  unit: string,
  access: OnlineAccess,
  line: GatewayPayment,
  onRequest: (line: GatewayPayment) => void,
) {
  const badge = (
    <Badge tone={line.disputed ? "danger" : line.held ? "warning" : "success"}>
      {result(line)}
    </Badge>
  );
  return {
    key: line.id,
    cells: [
      <div key="method" className="flex min-w-0 flex-col items-start gap-1 whitespace-normal">
        <span>{channelName(line.channel)}</span>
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
        {access.receipt && line.receiptId && <PrintButton unit={unit} id={line.receiptId} />}
        {access.request && line.available > 0 && !line.disputed && (
          <Button onClick={() => onRequest(line)}>{m.fee_online_request()}</Button>
        )}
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
      channelName(line.channel),
      result(line),
      line.amount,
      line.applied,
      line.held,
    ]),
    text: [0, 1, 2],
  };
}

type OnlineAccess = {
  receipt: boolean;
  refunds: boolean;
  settlements: boolean;
  reviews: boolean;
  request: boolean;
  decide: boolean;
  check: boolean;
  importBank: boolean;
};

function PaymentTabs({ access }: { access: OnlineAccess }) {
  if (!access.refunds && !access.settlements && !access.reviews) return null;
  return (
    <TabsList>
      <TabsTrigger value="payments">{m.fee_online_payments()}</TabsTrigger>
      {access.refunds && <TabsTrigger value="refunds">{m.fee_online_refunds()}</TabsTrigger>}
      {access.reviews && <TabsTrigger value="checks">{m.fee_check_title()}</TabsTrigger>}
      {access.settlements && <TabsTrigger value="payouts">{m.fee_online_payouts()}</TabsTrigger>}
    </TabsList>
  );
}

export function OnlinePaymentsPage({
  unit,
  access,
}: {
  unit: string | null;
  access: OnlineAccess;
}) {
  const list = useListView<View>("all");
  const [tab, setTab] = useState(access.decide && access.refunds ? "refunds" : "payments");
  const [payment, setPayment] = useState<GatewayPayment>();
  const [history, setHistory] = useState(false);
  const held = list.view === "held";
  const actions = useMemo(() => {
    if (!unit) return null;
    if (tab === "refunds")
      return <ExportMenu subject={m.fee_online_refunds()} table={() => refundTable(unit)} />;
    if (tab === "checks")
      return (
        <ExportMenu subject={m.fee_check_title()} table={() => gatewayCheckTable(unit, history)} />
      );
    if (tab === "payouts")
      return <ExportMenu subject={m.fee_online_payouts()} table={() => settlementTable(unit)} />;
    return (
      <ExportMenu
        subject={m.fee_online_title()}
        filtered={held}
        table={(filtered) => paymentTable(unit, filtered && held)}
      />
    );
  }, [unit, held, tab, history]);
  if (!unit) return <PageMessage>{m.fee_choose()}</PageMessage>;
  return (
    <Page>
      <PageHeader title={m.fee_online_title()} actions={actions} />
      <Block>
        <Tabs value={tab} onValueChange={setTab}>
          <PaymentTabs access={access} />
          <TabsContent value="payments">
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
              row={(line) => paymentRow(unit, access, line, setPayment)}
              empty={{ title: held ? m.fee_online_no_pending() : m.fee_online_no_credits() }}
            />
          </TabsContent>
          {access.refunds && (
            <TabsContent value="refunds">
              <RefundsPanel unit={unit} decide={access.decide} />
            </TabsContent>
          )}
          {access.reviews && (
            <TabsContent value="checks">
              <GatewayChecksPanel
                unit={unit}
                check={access.check}
                importBank={access.importBank}
                history={history}
                onHistory={setHistory}
              />
            </TabsContent>
          )}
          {access.settlements && (
            <TabsContent value="payouts">
              <SettlementsPanel unit={unit} check={access.check} importBank={access.importBank} />
            </TabsContent>
          )}
        </Tabs>
        {payment && access.request && (
          <RefundForm
            unit={unit}
            payment={payment}
            onClose={() => setPayment(undefined)}
            onSaved={() => {
              setPayment(undefined);
              if (access.refunds) setTab("refunds");
            }}
          />
        )}
      </Block>
    </Page>
  );
}

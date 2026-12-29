import type { PurchaseRegister, SchoolPurchase } from "@cendekia/api-client/procurement";
import { formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Select } from "@cendekia/ui/components/select";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { ArrowRightIcon, ClipboardTextIcon, GearIcon, PlusIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useMemo, useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ExportMenu } from "~/components/data-transfer/export-menu";
import { ListState, Pager } from "~/components/directory/directory-card";
import { PickUnit } from "~/components/states/pick-unit";

import { schoolRegister } from "../api/register";
import { day, receiptLines } from "../model/register";
import { Details, Fact } from "./controls";
import { actionNames, type PurchaseAction, PurchaseForm } from "./purchase-actions";
import { RequestEntry, RulesForm } from "./request-entry";

type Grants = Record<
  | "managesRules"
  | "setPurchaseRules"
  | "requestPurchase"
  | "decidePurchase"
  | "recordFoundationDecision"
  | "orderPurchase"
  | "receivePurchase"
  | "invoicePurchase"
  | "recordPurchasePayment"
  | "correctPurchasePayment"
  | "reviewPurchaseCorrection",
  boolean
>;
type Props = { unit: string; can: Grants };
function states() {
  return {
    pending: m.prc_pending(),
    foundation: m.prc_foundation(),
    approved: m.prc_approved(),
    rejected: m.prc_rejected(),
    ordered: m.prc_ordered(),
    received: m.prc_received(),
    invoiced: m.prc_invoiced(),
    paid: m.prc_paid(),
    correcting: m.prc_correcting(),
  };
}

function nextAction(p: SchoolPurchase, can: Grants, staff: string): PurchaseAction | undefined {
  const independent = p.requester.id !== staff;
  const steps: Partial<Record<SchoolPurchase["state"], [PurchaseAction, boolean]>> = {
    pending: ["decide", can.decidePurchase && independent],
    foundation: [
      "foundation",
      can.recordFoundationDecision && independent && p.principalId !== staff,
    ],
    approved: ["order", can.orderPurchase],
    ordered: ["receive", can.receivePurchase],
    received: ["invoice", can.invoicePurchase],
    invoiced: ["pay", can.recordPurchasePayment],
    paid: ["correct", can.correctPurchasePayment],
    correcting: [
      "review",
      can.reviewPurchaseCorrection && independent && p.corrections.at(-1)?.makerId !== staff,
    ],
  };
  const step = steps[p.state];
  return step?.[1] ? step[0] : undefined;
}

function State({ row }: { row: SchoolPurchase }) {
  const tone =
    row.state === "rejected"
      ? "danger"
      : row.state === "paid"
        ? "success"
        : row.state === "pending" || row.state === "correcting"
          ? "warning"
          : "info";
  return <Badge tone={tone}>{states()[row.state]}</Badge>;
}
function names(p: SchoolPurchase) {
  return p.request.lines.map((l) => l.item).join(", ");
}

function PurchaseFacts({ p }: { p: SchoolPurchase }) {
  return (
    <>
      <div className="flex flex-wrap items-center justify-between gap-2">
        <State row={p} />
        <strong className="text-base tabular-nums">{formatRupiah(p.total)}</strong>
      </div>
      <dl className="grid grid-cols-2 gap-3">
        <Fact label={m.prc_requester()}>{p.requester.name || m.prc_no_staff()}</Fact>
        <Fact label={m.prc_submitted()}>{day(p.submittedOn)}</Fact>
        <Fact label={m.prc_budget()}>{p.request.budget}</Fact>
        <Fact label={m.prc_check_rules()}>{p.policy.reference}</Fact>
        <Fact label={m.prc_foundation_limit()}>
          {p.policy.foundationAbove ? formatRupiah(p.policy.foundationAbove) : m.prc_without()}
        </Fact>
        <Fact label={m.prc_compare_limit()}>
          {p.policy.compareAbove ? formatRupiah(p.policy.compareAbove) : m.prc_without()}
        </Fact>
        <Fact label={m.prc_reason()}>{p.request.reason}</Fact>
        <Fact label={m.prc_why_no()}>{p.decision?.reason}</Fact>
        <Fact label={m.prc_foundation_ref()}>{p.foundation?.reference}</Fact>
      </dl>
      <div className="grid gap-3 rounded-xl bg-subtle p-3">
        {receiptLines(p).map((l) => (
          <div key={l.line} className="grid gap-1">
            <span className="font-medium">{l.item}</span>
            <div className="flex flex-wrap justify-between gap-1 tabular-nums">
              <span>
                {m.prc_per_item({
                  quantity: formatNumber(l.quantity),
                  price: formatRupiah(l.unitAmount),
                })}
              </span>
              <span>{formatRupiah(l.quantity * l.unitAmount)}</span>
            </div>
            {p.order && (
              <span className="text-muted-foreground">
                {m.prc_received_total({
                  count: formatNumber(l.accepted),
                  qty: formatNumber(l.quantity),
                })}
              </span>
            )}
          </div>
        ))}
      </div>
      {p.order && (
        <dl className="grid gap-3">
          {p.order.quotes.map((q, i) => (
            <Fact
              key={q.supplier}
              label={i === 0 ? m.prc_chosen() : m.prc_offer({ n: formatNumber(i + 1) })}
            >
              {q.supplier} {formatRupiah(q.amount)}
            </Fact>
          ))}
          <Fact label={m.prc_why_supplier()}>{p.order.reason}</Fact>
          <Fact label={m.prc_order_ref()}>{p.order.reference}</Fact>
          <Fact label={m.prc_siplah()}>{p.order.siplah}</Fact>
          <Fact label={m.prc_arkas()}>{p.order.arkas}</Fact>
          {p.deliveries.map((r) => (
            <Fact
              key={r.line + "-" + r.reference}
              label={r.reference + " — " + p.request.lines[r.line - 1]?.item}
            >
              {m.prc_delivery_row({
                accepted: formatNumber(r.accepted),
                damaged: formatNumber(r.damaged),
                missing: formatNumber(r.missing),
              })}
            </Fact>
          ))}
          <Fact label={m.prc_invoice_ref()}>{p.invoice?.reference}</Fact>
          <Fact label={m.prc_invoice_amount()}>{p.invoice && formatRupiah(p.invoice.amount)}</Fact>
          <Fact label={m.prc_pay_ref()}>{p.payment?.reference}</Fact>
          <Fact label={m.prc_paid_on()}>{p.payment && day(p.payment.paidOn)}</Fact>
          {p.corrections.map((r) => (
            <Fact
              key={r.payment.reference + r.reason + r.makerId}
              label={
                r.decision
                  ? r.decision.approve
                    ? m.prc_reversed()
                    : m.prc_declined()
                  : m.prc_correction_wait()
              }
            >
              {r.payment.reference} — {r.reason} {r.decision?.reason}
            </Fact>
          ))}
        </dl>
      )}
    </>
  );
}

function purchaseExport(data: PurchaseRegister, shown: SchoolPurchase[]) {
  const labels = states();
  return (
    <ExportMenu
      subject={m.prc_purchases()}
      filtered={shown.length !== data.items.length}
      table={(filtered) => ({
        header: [
          m.prc_lines(),
          m.prc_requester(),
          m.prc_submitted(),
          m.prc_budget(),
          m.prc_estimate(),
          m.prc_state(),
          m.prc_chosen(),
          m.prc_order_ref(),
          m.prc_siplah(),
          m.prc_arkas(),
          m.prc_invoice_ref(),
          m.prc_invoice_amount(),
          m.prc_pay_ref(),
        ],
        rows: (filtered ? shown : data.items).map((r) => {
          const supplier = chosen(r);
          return [
            names(r),
            r.requester.name,
            day(r.submittedOn),
            r.request.budget,
            r.total,
            labels[r.state],
            supplier ?? "",
            r.order?.reference ?? "",
            r.order?.siplah ?? "",
            r.order?.arkas ?? "",
            r.invoice?.reference ?? "",
            r.invoice?.amount ?? "",
            r.payment?.reference ?? "",
          ];
        }),
      })}
    />
  );
}
function chosen(row: SchoolPurchase) {
  return row.order?.quotes[0]?.supplier;
}
function Requests({ data, show }: { data: PurchaseRegister; show: (r: SchoolPurchase) => void }) {
  const [search, find] = useState("");
  const [filter, choose] = useState("all");
  const [start, page] = useState(0);
  const labels = useMemo(() => states(), []);
  const shown = data.items.filter(
    (r) =>
      (filter === "all" || filter === r.state) &&
      [
        names(r),
        r.requester.name,
        r.request.budget,
        r.order?.quotes[0]?.supplier,
        r.order?.reference,
        r.invoice?.reference,
      ]
        .join(" ")
        .toLowerCase()
        .includes(search.trim().toLowerCase()),
  );
  const status = useMemo(
    () => (
      <Select
        aria-label={m.prc_status_filter()}
        value={filter}
        onValueChange={(v) => {
          choose(v);
          page(0);
        }}
        options={[
          { value: "all", label: m.prc_all() },
          ...Object.entries(labels).map(([value, label]) => ({ value, label })),
        ]}
      />
    ),
    [filter, labels],
  );
  const reset = useMemo(
    () => (
      <Button
        onClick={() => {
          find("");
          choose("all");
          page(0);
        }}
      >
        {m.prc_clear()}
      </Button>
    ),
    [],
  );
  const empty = useMemo(() => <EmptyState title={m.prc_no_results()} action={reset} />, [reset]);
  return (
    <>
      <Toolbar
        inset
        search={search}
        placeholder={m.prc_purchase_search()}
        onSearch={(v) => {
          find(v);
          page(0);
        }}
        filters={status}
        actions={purchaseExport(data, shown)}
      />
      <DataList
        columns={[
          { label: m.prc_lines(), main: true },
          { label: m.prc_requester(), hide: "@2xl" },
          { label: m.prc_submitted(), hide: "@3xl" },
          { label: m.prc_estimate(), align: "right", strong: true, hide: "@xl" },
          { label: m.prc_state(), align: "right", width: "w-48", hide: "@lg" },
        ]}
        rows={shown.slice(start, start + 20).map((p) => ({
          key: p.id,
          onClick: () => show(p),
          cells: [
            <div className="grid min-w-0 gap-1" key="item">
              <span className="font-medium wrap-anywhere">{names(p)}</span>
              <span className="text-muted-foreground tabular-nums @xl:hidden">
                {formatRupiah(p.total)}
              </span>
              <span className="@lg:hidden">
                <State row={p} />
              </span>
            </div>,
            p.requester.name || m.prc_no_staff(),
            day(p.submittedOn),
            formatRupiah(p.total),
            <State key="status" row={p} />,
          ],
        }))}
        empty={empty}
      />
      <Pager
        previous={start ? () => page(start - 20) : undefined}
        next={shown.length > start + 20 ? () => page(start + 20) : undefined}
      />
    </>
  );
}
function RequestDetails({
  row,
  can,
  staff,
  open,
  close,
}: {
  row: SchoolPurchase;
  can: Grants;
  staff: string;
  open: (a: PurchaseAction) => void;
  close: () => void;
}) {
  const action = nextAction(row, can, staff);
  const button = useMemo(
    () =>
      action ? (
        <Button variant="primary" onClick={() => open(action)}>
          <ArrowRightIcon />
          {actionNames()[action]}
        </Button>
      ) : null,
    [action, open],
  );
  return (
    <Details title={names(row)} close={close} actions={button}>
      <PurchaseFacts p={row} />
      {row.state === "foundation" && can.recordFoundationDecision && !action && (
        <p>{m.prc_other_review()}</p>
      )}
    </Details>
  );
}
const icon = <ClipboardTextIcon />;
function PurchaseList({
  data,
  can,
  show,
  open,
}: {
  data: PurchaseRegister;
  can: Grants;
  show: (row: SchoolPurchase) => void;
  open: (target: "new" | "rules") => void;
}) {
  const add = useMemo(
    () =>
      can.requestPurchase && data.rules ? (
        <Button variant="primary" onClick={() => open("new")}>
          <PlusIcon />
          {m.prc_request()}
        </Button>
      ) : null,
    [can.requestPurchase, data.rules, open],
  );
  const settings = useMemo(
    () =>
      can.setPurchaseRules ? (
        <Button variant={data.rules ? "secondary" : "primary"} onClick={() => open("rules")}>
          <GearIcon />
          {data.rules ? m.prc_policies() : m.prc_new_rule()}
        </Button>
      ) : null,
    [can.setPurchaseRules, data.rules, open],
  );
  const header = data.items.length > 0;
  const tools = (
    <>
      {data.rules && settings}
      {header && add && <div className="hidden sm:contents">{add}</div>}
    </>
  );
  return (
    <>
      <PageHeader title={m.prc_purchases()} actions={tools} />
      <Block>
        <Card>
          {!header ? (
            <EmptyState
              icon={icon}
              title={data.rules ? m.prc_no_requests() : m.prc_missing_rules()}
              description={
                data.rules || settings
                  ? undefined
                  : can.managesRules
                    ? m.prc_manage_rules()
                    : m.prc_waiting_rules()
              }
              action={data.rules ? add : settings}
            />
          ) : (
            <Requests data={data} show={show} />
          )}
        </Card>
      </Block>
      {header && add && <ActionDock>{add}</ActionDock>}
    </>
  );
}
function Register({ unit, can, data }: { data: PurchaseRegister } & Props) {
  const client = useQueryClient();
  const api = schoolRegister(unit);
  const [surface, open] = useState<"rules" | "new" | PurchaseAction>();
  const [selected, show] = useState<SchoolPurchase>();
  const row = surface ? selected : data.items.find((r) => r.id === selected?.id);
  const refresh = () => client.invalidateQueries({ queryKey: ["procurement", unit, "purchases"] });
  const close = () => {
    open(undefined);
    void refresh();
  };
  const done = (text: string) => {
    close();
    show(undefined);
    toast.success(text);
  };
  const props = { api, done, close, today: data.today };
  if (surface === "new") return <RequestEntry {...props} />;
  return (
    <Page>
      <PurchaseList data={data} can={can} show={show} open={open} />
      {row && (
        <RequestDetails
          row={row}
          can={can}
          staff={data.staffId}
          open={(which) => {
            show(row); // the form acts on the request its person read
            open(which);
          }}
          close={() => show(undefined)}
        />
      )}
      {surface === "rules" && (
        <RulesForm {...props} rules={data.rules} version={data.rulesVersion} />
      )}
      {row && surface && surface !== "rules" && (
        <PurchaseForm {...props} action={surface} row={row} />
      )}
    </Page>
  );
}

function Purchases({ unit, can }: Props) {
  const query = useQuery({
    queryKey: ["procurement", unit, "purchases"],
    queryFn: schoolRegister(unit).purchases,
    gcTime: 0,
  });
  return (
    <ListState query={query} explain={errorMessage}>
      {(data) => <Register unit={unit} can={can} data={data} />}
    </ListState>
  );
}

export function PurchasesPage({ unit, can }: { unit: string | null; can: Grants }) {
  return unit ? (
    <Purchases key={unit} unit={unit} can={can} />
  ) : (
    <PickUnit title={m.prc_purchases()} />
  );
}

import type { CollectionRefund } from "@cendekia/api-client/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { useState } from "react";

import { allPages } from "~/api/all-pages";
import { momentText } from "~/lib/day-text";

import { refundRequests } from "../hooks/fees-api";
import { FeeList, useListView } from "./fee-list";
import { channelName, refundReasons, refundStates } from "./gateway-labels";
import { RefundForm } from "./refund-form";

export async function refundTable(unit: string) {
  const items = await allPages((cursor) => refundRequests(unit, cursor));
  return {
    header: [
      m.fee_proposed_at(),
      m.fee_online_maker(),
      m.fee_online_request_id(),
      m.fee_online_payment_id(),
      m.fee_paid_how(),
      m.fee_correct_reason(),
      m.fee_status(),
      m.fee_online_refund_amount(),
    ],
    rows: items.map((r) => [
      momentText(r.requestedAt),
      r.requestedByName || r.requestedBy,
      r.id,
      r.paymentId,
      channelName(r.channel),
      refundReasons[r.reason](),
      refundStates[r.status].label(),
      r.amount,
    ]),
    text: [0, 1, 2, 3, 4, 5, 6],
  };
}

export function RefundsPanel({ unit, decide }: { unit: string; decide: boolean }) {
  const [review, setReview] = useState<CollectionRefund>();
  const list = useListView<"pending" | "all">(decide ? "pending" : "all");
  const close = () => setReview(undefined);
  return (
    <>
      <FeeList<CollectionRefund, "pending" | "all">
        unit={unit}
        list={list}
        name="refunds"
        load={(view, cursor) => refundRequests(unit, cursor, view === "pending")}
        views={[
          { value: "pending", label: m.fee_proposal_proposed() },
          { value: "all", label: m.fee_statement_all() },
        ]}
        viewLabel={m.fee_status()}
        columns={[
          { label: m.fee_online_refund_amount(), main: true },
          { label: m.fee_correct_reason(), width: "w-60", hide: "@3xl" },
          { label: m.fee_status(), width: "w-52", hide: "@3xl" },
        ]}
        empty={{
          title:
            list.view === "pending" ? m.fee_online_no_decisions() : m.fee_online_refund_empty(),
        }}
        row={(r) => {
          const maker = r.requestedByName || r.requestedBy;
          const state = refundStates[r.status];
          const detail = (
            <div key="reason" className="flex flex-col gap-1 whitespace-normal">
              <span>{refundReasons[r.reason]()}</span>
              <span className="text-xs text-muted-foreground">
                {channelName(r.channel)}, {momentText(r.requestedAt)}
              </span>
            </div>
          );
          const action = (
            <div key="action" className="flex flex-col items-start gap-2 whitespace-normal">
              {(list.view === "all" || !r.canDecide) && (
                <Badge tone={state.tone}>{state.label()}</Badge>
              )}
              {r.disputed && <Badge tone="danger">{m.fee_online_difference()}</Badge>}
              {decide && r.canDecide && (
                <Button variant="secondary" onClick={() => setReview(r)}>
                  {m.fee_online_refund_review()}
                </Button>
              )}
            </div>
          );
          return {
            key: r.id,
            cells: [
              <div
                key="request"
                className="flex min-w-0 flex-col items-start gap-1 wrap-anywhere whitespace-normal"
              >
                <strong className="text-base tabular-nums">{formatRupiah(r.amount)}</strong>
                <span className="font-normal">{maker}</span>
                <div className="font-normal @3xl:hidden">{detail}</div>
                <div className="mt-1 font-normal @3xl:hidden">{action}</div>
                {r.status === "approved" && !r.disputed && (
                  <p className="mt-1 font-normal">
                    {decide ? m.fee_online_refund_note() : m.fee_online_refund_next()}
                  </p>
                )}
                {(!r.canDecide || !decide) && (
                  <details className="max-w-full font-normal text-muted-foreground">
                    <summary className="cursor-pointer py-2 text-foreground pointer-coarse:py-3">
                      {m.fee_online_request_id()}
                    </summary>
                    <p className="select-all">{r.id}</p>
                    <p className="mt-2">{m.fee_online_payment_id()}</p>
                    <p className="select-all">{r.paymentId}</p>
                  </details>
                )}
              </div>,
              detail,
              action,
            ],
          };
        }}
      />
      {review && (
        <RefundForm
          unit={unit}
          request={review}
          onClose={close}
          onSaved={() => {
            close();
            list.show("all");
          }}
        />
      )}
    </>
  );
}

import {
  approveDepositCorrection,
  cancelDepositCorrection,
  createDepositCorrection,
  getDeposit,
  getDepositCorrection,
  listDepositCorrections,
  listDeposits,
  rejectDepositCorrection,
  type DepositCorrection,
  type CollectiveDeposit,
} from "@cendekia/api-client/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { Field } from "@cendekia/ui/components/field";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { Block } from "~/components/page/page";
import { CashWriteState } from "~/components/states/cash-write-state";
import { ErrorState } from "~/components/states/error-state";
import { useCashRows, useCashWrite } from "~/hooks/use-cash-write";

import { saved, useRequestList } from "../hooks/use-request-list";
import { Confirm, ListState } from "./controls";

function DepositRow({ unit, row }: { unit: string; row: CollectiveDeposit }) {
  const [open, setOpen] = useState(false);
  const detail = useQuery({
    queryKey: ["cash", unit, "deposit", row.id],
    enabled: open,
    queryFn: () => saved(getDeposit(row.id, { headers: { "X-Unit-ID": unit } })),
  });
  const [line, setLine] = useState("");
  const [reverse, setReverse] = useState(false);
  const [amount, setAmount] = useState<number | null>(null);
  const write = useCashWrite<DepositCorrection>(unit, () => {
    setLine("");
    setAmount(null);
    setReverse(false);
  });
  const lines = eligibleLines(detail.data);
  const selected = lines.find((item) => item.depositLineId === line);
  return (
    <Card className="grid gap-3 p-4">
      <Button disabled={write.busy} aria-expanded={open} onClick={() => setOpen(!open)}>
        {row.postedOn} · {formatRupiah(row.total)} · {row.count}
      </Button>
      {open && detail.isError && <ErrorState onRetry={() => void detail.refetch()} />}
      {open && detail.data && (
        <>
          {lines.map((item) => (
            <label
              key={item.depositLineId}
              className="flex min-h-11 items-center gap-2 wrap-anywhere"
            >
              <input
                type="radio"
                disabled={write.busy}
                name={row.id}
                checked={line === item.depositLineId}
                onChange={() => {
                  setLine(item.depositLineId);
                  setAmount(null);
                  setReverse(false);
                }}
              />
              {item.receiptNumber} · {formatRupiah(item.amount)}
            </label>
          ))}
          {selected && (
            <>
              <label className="flex min-h-11 items-center gap-2">
                <input
                  type="checkbox"
                  checked={reverse}
                  disabled={write.busy}
                  onChange={(e) => {
                    setReverse(e.target.checked);
                    setAmount(null);
                  }}
                />
                {m.ledger_kind_reversal()}
              </label>
              {!reverse && (
                <Field label={m.cash_actual()}>
                  <RupiahInput
                    value={amount ?? 0}
                    disabled={write.busy}
                    onValueChange={setAmount}
                  />
                </Field>
              )}
              {(reverse ||
                (amount !== selected.amount &&
                  (amount ?? 0) > 0 &&
                  (amount ?? 0) <= 100000000)) && (
                <Confirm
                  key={line + ":" + amount}
                  reason
                  label={amount ? m.cash_correct() : m.ledger_kind_reversal()}
                  busy={write.busy}
                  submit={(reason) =>
                    write.send((headers) =>
                      saved(
                        createDepositCorrection(
                          {
                            depositLineId: line,
                            reason,
                            ...(amount ? { correctedAmount: amount } : {}),
                          },
                          { headers },
                        ),
                      ),
                    )
                  }
                />
              )}
            </>
          )}
        </>
      )}
      <CashWriteState write={write} />
    </Card>
  );
}
export function DepositHistory({ unit }: { unit: string }) {
  const { items, query } = useRequestList(unit, "deposits", listDeposits);
  return (
    <Block>
      {items.map((row) => (
        <DepositRow unit={unit} key={row.id} row={row} />
      ))}
      <ListState query={query} />
    </Block>
  );
}
type Access = { unit: string; approve?: boolean; create?: boolean };
function CorrectionRow({
  unit,
  row,
  approve,
  create,
  onHold,
}: Access & { row: DepositCorrection; onHold: (busy: boolean) => void }) {
  const [open, setOpen] = useState(false);
  const write = useCashWrite<DepositCorrection>(unit, undefined, onHold);
  const detail = useQuery({
    queryKey: ["cash", unit, "correction", row.id],
    enabled: open,
    queryFn: () => saved(getDepositCorrection(row.id, { headers: { "X-Unit-ID": unit } })),
  });
  const status = {
    pending: m.deduction_status_pending(),
    approved: m.approvals_status_approved(),
    rejected: m.approvals_status_rejected(),
    cancelled: m.deduction_status_cancelled(),
  };
  const current = detail.data ?? row;
  return (
    <Card className="grid gap-3 p-4">
      <strong>
        {formatRupiah(current.originalAmount)} →{" "}
        {current.correctedAmount ? formatRupiah(current.correctedAmount) : m.ledger_kind_reversal()}
      </strong>
      <Button aria-expanded={open} onClick={() => setOpen(!open)}>
        {status[current.status]}
      </Button>
      {open && detail.isError && <ErrorState onRetry={() => void detail.refetch()} />}
      {open && detail.data && (
        <>
          <p className="wrap-anywhere">
            {m.cash_line()} · {current.depositLineId}
          </p>
          <p className="wrap-anywhere">{current.reason}</p>
          {current.decisionReason && <p className="wrap-anywhere">{current.decisionReason}</p>}
          {current.status === "pending" && approve && (
            <>
              <Confirm
                label={m.approvals_action_approve()}
                busy={write.busy}
                submit={() =>
                  write.send(
                    (headers) => saved(approveDepositCorrection(row.id, { headers })),
                    current.version,
                  )
                }
              />
              <Confirm
                label={m.approvals_action_reject()}
                reason
                busy={write.busy}
                submit={(reason) =>
                  write.send(
                    (headers) => saved(rejectDepositCorrection(row.id, { reason }, { headers })),
                    current.version,
                  )
                }
              />
            </>
          )}
          {current.status === "pending" && create && (
            <Confirm
              label={m.deduction_cancel()}
              busy={write.busy}
              submit={() =>
                write.send(
                  (headers) => saved(cancelDepositCorrection(row.id, { headers })),
                  current.version,
                )
              }
            />
          )}
        </>
      )}
      <CashWriteState write={write} />
    </Card>
  );
}
export function CorrectionList(props: Access) {
  const { items, query } = useRequestList(
    props.unit,
    props.approve ? "pending-corrections" : "corrections",
    (params, options) =>
      listDepositCorrections({ ...params, ...(props.approve && { status: "pending" }) }, options),
  );
  const { rows, hold } = useCashRows(items);
  return (
    <Block>
      <h2 className="font-semibold">{m.cash_correct()}</h2>
      {rows.map((row) => (
        <CorrectionRow
          key={row.id + ":" + row.version}
          {...props}
          row={row}
          onHold={(busy) => hold(row, busy)}
        />
      ))}
      {query.isSuccess && !rows.length && props.approve && <p>{m.approvals_queue_empty()}</p>}
      <ListState query={query} />
    </Block>
  );
}

function eligibleLines(deposit?: CollectiveDeposit) {
  return (
    deposit?.lines?.filter(
      (item) => !item.reversed && (item.status === "pending" || item.status === "credited"),
    ) ?? []
  );
}

import {
  listCustodyAccounts,
  listDeductionPurposes,
  listPurposePayments,
  createPurposePayment,
  approvePurposePayment,
  rejectPurposePayment,
  type PurposePayment,
} from "@cendekia/api-client/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Card } from "@cendekia/ui/components/card";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { Select } from "@cendekia/ui/components/select";
import { useState } from "react";

import { Block, Page, PageHeader } from "~/components/page/page";
import { CashWriteState } from "~/components/states/cash-write-state";
import { useCashWrite, useCashRows } from "~/hooks/use-cash-write";

import { saved, useRequestList } from "../hooks/use-request-list";
import { Confirm, ListState } from "./controls";

export function Source({
  unit,
  payment,
  value,
  choose,
  disabled,
}: {
  unit: string;
  payment?: boolean;
  value: string;
  choose: (id: string) => void;
  disabled: boolean;
}) {
  const sources = useRequestList(unit, "custody", listCustodyAccounts);
  return (
    <>
      <Field label={m.purpose_payment_field_from()}>
        <Select
          disabled={disabled}
          value={value || undefined}
          onValueChange={choose}
          options={sources.items
            .filter((a) => a.status === "active" && a.kind !== (payment ? "staff" : "bank"))
            .map((a) => ({ value: a.id, label: a.label }))}
        />
      </Field>
      <ListState query={sources.query} />
    </>
  );
}

function PaymentForm({ unit }: { unit: string }) {
  const purposes = useRequestList(unit, "purposes", listDeductionPurposes);
  const [purposeId, choose] = useState("");
  const [amount, setAmount] = useState<number | null>(null);
  const [paidFromAccountId, from] = useState("");
  const [recipient, to] = useState("");
  const [reference, setReference] = useState("");
  const write = useCashWrite<PurposePayment>(unit, () => {
    setAmount(null);
    to("");
    setReference("");
  });
  return (
    <Card className="grid gap-3 p-4">
      <fieldset disabled={write.busy} className="grid min-w-0 gap-3">
        <Field label={m.purpose_payment_field_purpose()}>
          <Select
            disabled={write.busy}
            value={purposeId || undefined}
            onValueChange={choose}
            options={purposes.items.map((p) => ({
              value: p.id,
              label: p.name + " · " + formatRupiah(p.payableBalance ?? 0),
            }))}
          />
        </Field>
        <ListState query={purposes.query} />
        <Source unit={unit} payment value={paidFromAccountId} choose={from} disabled={write.busy} />
        <Field label={m.purpose_payment_field_amount()}>
          <RupiahInput value={amount ?? 0} onValueChange={setAmount} />
        </Field>
        <Field label={m.purpose_payment_field_recipient()}>
          <Input value={recipient} onChange={(e) => to(e.target.value)} />
        </Field>
        <Field label={m.purpose_payment_field_reference()}>
          <Input value={reference} onChange={(e) => setReference(e.target.value)} />
        </Field>
      </fieldset>
      {purposeId &&
        paidFromAccountId &&
        recipient.trim() &&
        reference.trim() &&
        amount !== null &&
        amount > 0 && (
          <Confirm
            label={m.purpose_payment_submit()}
            busy={write.busy}
            submit={() =>
              write.send((headers) =>
                saved(
                  createPurposePayment(
                    { purposeId, amount, recipient, reference, paidFromAccountId },
                    { headers },
                  ),
                ),
              )
            }
          />
        )}
      <CashWriteState write={write} />
    </Card>
  );
}

function PaymentRow({
  unit,
  row,
  approve,
  onHold,
}: {
  unit: string;
  row: PurposePayment;
  approve: boolean;
  onHold: (v: boolean) => void;
}) {
  const write = useCashWrite<PurposePayment>(unit, undefined, onHold);
  const statuses = {
    paid: m.purpose_payment_status_paid(),
    pending_approval: m.purpose_payment_status_pending(),
    rejected: m.purpose_payment_status_rejected(),
  };
  return (
    <Card className="grid gap-2 p-4 wrap-anywhere">
      <strong>
        {row.recipient} · {formatRupiah(row.amount)}
      </strong>
      <p>
        {row.reference} · {statuses[row.status]}
      </p>
      <p>
        {m.purpose_payment_field_purpose()} · {row.purposeId}
      </p>
      <p>
        {m.purpose_payment_field_from()} · {row.paidFromAccountId}
      </p>
      {row.decisionReason}
      {approve && row.status === "pending_approval" && (
        <>
          <Confirm
            label={m.approvals_action_approve()}
            busy={write.busy}
            submit={() =>
              write.send(
                (headers) => saved(approvePurposePayment(row.id, { headers })),
                row.version,
              )
            }
          />
          <Confirm
            label={m.approvals_action_reject()}
            reason
            busy={write.busy}
            submit={(reason) =>
              write.send(
                (headers) => saved(rejectPurposePayment(row.id, { reason }, { headers })),
                row.version,
              )
            }
          />
        </>
      )}
      <CashWriteState write={write} />
    </Card>
  );
}
export function PaymentList({ unit, approve = false }: { unit: string; approve?: boolean }) {
  const { items, query } = useRequestList(unit, "payments", listPurposePayments);
  const { rows, hold } = useCashRows(items);
  return (
    <Block>
      <h2 className="font-semibold">{m.nav_payments()}</h2>
      {rows
        .filter((r) => !approve || r.status === "pending_approval")
        .map((row) => (
          <PaymentRow
            key={row.id + ":" + row.version}
            unit={unit}
            row={row}
            approve={approve}
            onHold={(busy) => hold(row, busy)}
          />
        ))}
      <ListState query={query} />
    </Block>
  );
}
export function LivePayments({ unit, canCreate }: { unit: string; canCreate: boolean }) {
  return (
    <Page>
      <PageHeader title={m.purpose_payment_dialog_title()} />
      {canCreate && (
        <Block>
          <PaymentForm unit={unit} />
        </Block>
      )}
      <PaymentList unit={unit} />
    </Page>
  );
}

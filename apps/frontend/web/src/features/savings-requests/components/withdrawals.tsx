import {
  listSavingsAccounts,
  listWithdrawals,
  createWithdrawal,
  getWithdrawal,
  cancelWithdrawal,
  type Withdrawal,
} from "@cendekia/api-client/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { Field } from "@cendekia/ui/components/field";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { Select } from "@cendekia/ui/components/select";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { Block, Page, PageHeader } from "~/components/page/page";
import { CashWriteState } from "~/components/states/cash-write-state";
import { ErrorState } from "~/components/states/error-state";
import { useCashWrite, useCashRows } from "~/hooks/use-cash-write";

import { saved, useRequestList } from "../hooks/use-request-list";
import { Confirm, ListState } from "./controls";
import { Desk } from "./desk";
import { Source } from "./payments";

function WithdrawalForm({ unit }: { unit: string }) {
  const accounts = useRequestList(unit, "accounts", listSavingsAccounts);
  const [accountId, choose] = useState("");
  const [amount, setAmount] = useState<number | null>(null);
  const [paidFromAccountId, from] = useState("");
  const write = useCashWrite<Withdrawal>(unit, () => {
    setAmount(null);
    choose("");
  });
  return (
    <Card className="grid gap-3 p-4">
      <fieldset disabled={write.busy} className="grid min-w-0 gap-3">
        <Field label={m.withdrawal_form_student()}>
          <Select
            disabled={write.busy}
            value={accountId || undefined}
            onValueChange={choose}
            options={accounts.items
              .filter((a) => a.status === "active")
              .map((a) => ({ value: a.id, label: a.studentName ?? a.studentId }))}
          />
        </Field>
        <ListState query={accounts.query} />
        <Source unit={unit} value={paidFromAccountId} choose={from} disabled={write.busy} />
        <Field label={m.withdrawal_form_amount()}>
          <RupiahInput value={amount ?? 0} onValueChange={setAmount} />
        </Field>
      </fieldset>
      {paidFromAccountId && accountId && amount !== null && amount > 0 && (
        <Confirm
          label={m.withdrawal_form_submit()}
          busy={write.busy}
          submit={() =>
            write.send((headers) =>
              saved(createWithdrawal({ accountId, amount, paidFromAccountId }, { headers })),
            )
          }
        />
      )}
      <CashWriteState write={write} />
    </Card>
  );
}

type Props = { unit: string; canApprove: boolean; canCancel: boolean };
function WithdrawalRow({
  unit,
  row,
  canApprove,
  canCancel,
  onHold,
}: Props & { row: Withdrawal; onHold: (v: boolean) => void }) {
  const [open, toggle] = useState(false);
  const write = useCashWrite<Withdrawal>(unit, undefined, onHold);
  const query = useQuery({
    queryKey: ["cash", unit, "withdrawal", row.id],
    enabled: open,
    queryFn: async () => {
      const response = await getWithdrawal(row.id, {
        headers: { "X-Unit-ID": unit, Accept: "application/json" },
      });
      if (response.status !== 200 || response.data instanceof Blob)
        throw new Error("Withdrawal unavailable");
      return response.data;
    },
  });
  const current = query.data ?? row;
  const statuses = {
    pending_approval: m.deduction_status_pending(),
    approved: m.deduction_status_approved(),
    declined: m.deduction_status_declined(),
    expired: m.deduction_status_expired(),
    cancelled: m.deduction_status_cancelled(),
  };
  return (
    <Card className="grid gap-2 p-4 wrap-anywhere">
      <strong>
        {current.studentName ?? current.studentId} · {formatRupiah(current.amount)}
      </strong>
      <p>{statuses[current.status]}</p>
      <Button aria-expanded={open} onClick={() => toggle(!open)}>
        {m.withdrawal_pin_review_title()}
      </Button>
      {open && query.isError && <ErrorState onRetry={() => void query.refetch()} />}
      {open && query.data && (
        <>
          <p>
            {m.purpose_payment_field_from()} · {current.paidFromAccountId}
          </p>
          <p>
            {current.note} {current.cancelReason}
          </p>
          <Desk unit={unit} row={current} withdrawal canApprove={canApprove} />
          {canCancel && current.status === "pending_approval" && (
            <Confirm
              label={m.deduction_cancel()}
              reason
              busy={write.busy}
              submit={(reason) =>
                write.send(
                  (headers) => saved(cancelWithdrawal(row.id, { reason }, { headers })),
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
export function LiveWithdrawals({ canCreate, ...props }: Props & { canCreate: boolean }) {
  const { items, query } = useRequestList(props.unit, "withdrawals", listWithdrawals);
  const { rows, hold } = useCashRows(items);
  return (
    <Page>
      <PageHeader title={m.nav_withdrawals()} />
      <Block>
        {canCreate && <WithdrawalForm unit={props.unit} />}
        {rows.map((row) => (
          <WithdrawalRow
            {...props}
            key={row.id + ":" + row.version}
            row={row}
            onHold={(busy) => hold(row, busy)}
          />
        ))}
        <ListState query={query} />
      </Block>
    </Page>
  );
}

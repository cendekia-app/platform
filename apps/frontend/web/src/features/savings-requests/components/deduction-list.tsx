import {
  cancelDeduction,
  createDeductions,
  getDeduction,
  listDeductions,
  listDeductionPurposes,
  listSavingsAccounts,
  type DeductionBatch,
  type Deduction,
} from "@cendekia/api-client/finance";
import { listClassGroups } from "@cendekia/api-client/roster";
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
import { useCashRows, useCashWrite } from "~/hooks/use-cash-write";

import { saved, useRequestList } from "../hooks/use-request-list";
import { Confirm, ListState } from "./controls";
import { Desk } from "./desk";

function BatchForm({ unit }: { unit: string }) {
  const purposes = useRequestList(unit, "purposes", listDeductionPurposes);
  const accounts = useRequestList(unit, "accounts", listSavingsAccounts);
  const classes = useRequestList(unit, "classes", listClassGroups);
  const [purposeId, choose] = useState("");
  const [amount, setAmount] = useState<number | null>(null);
  const [ids, setIds] = useState<string[]>([]);
  const [group, setGroup] = useState("");
  const [byClass, setByClass] = useState(false);
  const purpose = purposes.items.find((p) => p.id === purposeId && p.status === "active");
  const write = useCashWrite<DeductionBatch>(unit, () => {
    setIds([]);
    setGroup("");
    setAmount(null);
  });
  const valid = validBatch(amount, purpose, byClass, group, ids);
  return (
    <Card className="grid gap-4 p-4">
      <fieldset className="grid min-w-0 gap-3" disabled={write.busy}>
        <Field label={m.deduction_form_purpose()}>
          <Select
            disabled={write.busy}
            value={purposeId || undefined}
            onValueChange={choose}
            options={purposes.items
              .filter((p) => p.status === "active")
              .map((p) => ({ value: p.id, label: p.name }))}
          />
        </Field>
        <ListState query={purposes.query} />
        <Field
          label={m.deduction_form_amount()}
          hint={
            purpose?.maxAmount
              ? m.deduction_form_max_hint({ amount: formatRupiah(purpose.maxAmount) })
              : m.deduction_form_no_limit()
          }
        >
          <RupiahInput value={amount ?? 0} onValueChange={setAmount} />
        </Field>
        <label className="flex min-h-11 items-center gap-2">
          <input type="checkbox" checked={byClass} onChange={(e) => setByClass(e.target.checked)} />
          {m.deduction_form_target_class()}
        </label>
        {byClass ? (
          <>
            <Field label={m.deduction_form_class()}>
              <Select
                disabled={write.busy}
                value={group || undefined}
                onValueChange={setGroup}
                options={classes.items.map((c) => ({ value: c.id, label: c.name }))}
              />
            </Field>
            <ListState query={classes.query} />
          </>
        ) : (
          <>
            <div className="grid max-h-64 overflow-y-auto">
              {accounts.items
                .filter((a) => a.status === "active")
                .map((a) => (
                  <label key={a.id} className="flex min-h-11 items-center gap-2 wrap-anywhere">
                    <input
                      type="checkbox"
                      checked={ids.includes(a.id)}
                      onChange={(e) =>
                        setIds(e.target.checked ? [...ids, a.id] : ids.filter((id) => id !== a.id))
                      }
                    />
                    {a.studentName ?? a.studentId}
                  </label>
                ))}
            </div>
            <ListState query={accounts.query} />
          </>
        )}
      </fieldset>
      <p>{m.deduction_form_desc()}</p>
      {valid && amount && (
        <Confirm
          key={JSON.stringify([purposeId, amount, ids, group, byClass])}
          label={m.deduction_request_action()}
          busy={write.busy}
          submit={() =>
            write.send((headers) =>
              saved(
                createDeductions(
                  {
                    purposeId,
                    amount,
                    ...(byClass ? { classGroupId: group } : { accountIds: ids }),
                  },
                  { headers },
                ),
              ),
            )
          }
        />
      )}
      <CashWriteState write={write} />
      {write.data && <BatchResult batch={write.data} accounts={accounts.items} />}
    </Card>
  );
}

type Props = { unit: string; canApprove: boolean; canCancel: boolean };
function DeductionRow({
  unit,
  row,
  canApprove,
  canCancel,
  onHold,
}: Props & { row: Deduction; onHold: (busy: boolean) => void }) {
  const [open, setOpen] = useState(false);
  const write = useCashWrite<Deduction>(unit, undefined, onHold);
  const query = useQuery({
    queryKey: ["cash", unit, "deduction", row.id],
    enabled: open,
    queryFn: async () => {
      const result = await getDeduction(row.id, {
        headers: { "X-Unit-ID": unit, Accept: "application/json" },
      });
      if (result.status !== 200 || result.data instanceof Blob)
        throw new Error("Could not load deduction");
      return result.data;
    },
  });
  const status = {
    pending_approval: m.deduction_status_pending(),
    approved: m.deduction_status_approved(),
    declined: m.deduction_status_declined(),
    expired: m.deduction_status_expired(),
    cancelled: m.deduction_status_cancelled(),
  };
  const current = query.data ?? row;
  return (
    <Card className="grid gap-2 p-4">
      <strong className="wrap-anywhere">
        {current.studentName ?? current.studentId} · {current.purposeName}
      </strong>
      <p>
        {formatRupiah(current.amount)} · {status[current.status]}
      </p>
      <Button aria-expanded={open} onClick={() => setOpen(!open)}>
        {m.deduction_sheet_title()}
      </Button>
      {open && query.isError && <ErrorState onRetry={() => void query.refetch()} />}
      {open && query.data && (
        <>
          <p>
            {m.deduction_fact_expires()} · {new Date(current.expiresAt).toLocaleString("id-ID")}
          </p>
          {current.cancelReason}
          <Desk unit={unit} row={current} canApprove={canApprove} />
          {canCancel && current.status === "pending_approval" && (
            <Confirm
              label={m.deduction_cancel()}
              reason
              busy={write.busy}
              submit={(reason) =>
                write.send(
                  (headers) => saved(cancelDeduction(row.id, { reason }, { headers })),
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

export function LiveDeductions({
  unit,
  canCreate,
  canApprove,
  canCancel,
}: Props & { canCreate: boolean }) {
  const { items, query } = useRequestList(unit, "deductions", listDeductions);
  const { rows, hold } = useCashRows(items);
  return (
    <Page>
      <PageHeader title={m.nav_deductions()} />
      <Block>
        {canCreate && <BatchForm unit={unit} />}
        {rows.map((row) => (
          <DeductionRow
            unit={unit}
            key={row.id + ":" + row.version}
            row={row}
            canCancel={canCancel}
            canApprove={canApprove}
            onHold={(busy) => hold(row, busy)}
          />
        ))}
        <ListState query={query} />
      </Block>
    </Page>
  );
}

function validBatch(
  amount: number | null,
  purpose: { maxAmount?: number | null } | undefined,
  byClass: boolean,
  group: string,
  ids: string[],
) {
  return (
    amount !== null &&
    amount > 0 &&
    purpose &&
    amount <= (purpose.maxAmount ?? 100000000) &&
    (byClass ? group : ids.length > 0 && ids.length <= 60)
  );
}
function BatchResult({
  batch,
  accounts,
}: {
  batch: DeductionBatch;
  accounts: { studentId: string; studentName?: string | null }[];
}) {
  const skipped = {
    no_account: m.savings_accounts_empty(),
    account_closed: m.teller_closed(),
    account_frozen: m.deduction_skip_frozen(),
  };
  return (
    <output className="grid gap-2">
      <strong>
        {m.deduction_form_total()} · {batch.count} · {formatRupiah(batch.total)}
      </strong>
      {m.deduction_form_skipped_heading({ count: batch.skipped.length })}
      {batch.skipped.map((s) => (
        <span key={s.studentId} className="wrap-anywhere">
          {accounts.find((a) => a.studentId === s.studentId)?.studentName ?? s.studentId} ·{" "}
          {skipped[s.reason]}
        </span>
      ))}
    </output>
  );
}

import {
  listDeductionPurposes,
  createDeductionPurpose,
  requestPurposeDeactivation,
  requestPurposeReactivation,
  approvePurposeChange,
  rejectPurposeChange,
  type DeductionPurpose,
} from "@cendekia/api-client/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { useState } from "react";

import { Block } from "~/components/page/page";
import { CashWriteState } from "~/components/states/cash-write-state";
import { useCashRows, useCashWrite } from "~/hooks/use-cash-write";

import { saved, useRequestList } from "../hooks/use-request-list";
import { Confirm, ListState } from "./controls";

function Proposal({ unit }: { unit: string }) {
  const [name, setName] = useState("");
  const [cap, setCap] = useState<number | null>(null);
  const write = useCashWrite<DeductionPurpose>(unit, () => {
    setName("");
    setCap(null);
  });
  return (
    <Card className="p-4">
      <form
        className="grid gap-4"
        onSubmit={(e) => {
          e.preventDefault();
          write.send((headers) =>
            saved(
              createDeductionPurpose(
                { name: name.trim(), ...(cap ? { maxAmount: cap } : {}) },
                { headers },
              ),
            ),
          );
        }}
      >
        <Field label={m.purpose_field_name()}>
          <Input
            value={name}
            onChange={(e) => setName(e.target.value)}
            minLength={3}
            maxLength={60}
            required
            disabled={write.busy}
          />
        </Field>
        <Field label={m.purpose_field_limit()} hint={m.purpose_field_limit_hint()}>
          <RupiahInput value={cap ?? 0} onValueChange={setCap} disabled={write.busy} />
        </Field>
        <Button
          type="submit"
          variant="primary"
          disabled={write.busy || name.trim().length < 3 || (cap ?? 0) > 100000000}
        >
          {m.purpose_propose_action()}
        </Button>
        {write.data && <output>{m.purpose_toast_proposed()}</output>}
        <CashWriteState write={write} />
      </form>
    </Card>
  );
}
type Access = { unit: string; propose?: boolean; approve?: boolean };
export function PurposeList(props: Access) {
  const { items, query } = useRequestList(props.unit, "purposes", listDeductionPurposes);
  const { rows, hold } = useCashRows(items.filter((row) => !props.approve || row.pendingAction));
  return (
    <Block>
      <h2 className="font-semibold">{m.purpose_list_title()}</h2>
      {props.propose && <Proposal unit={props.unit} />}
      {rows.map((row) => (
        <PurposeRow
          key={row.id + ":" + row.version}
          row={row}
          onHold={(busy) => hold(row, busy)}
          {...props}
        />
      ))}
      {props.approve && query.isSuccess && !rows.length && !query.hasNextPage && (
        <p>{m.approvals_queue_empty()}</p>
      )}
      <ListState query={query} />
    </Block>
  );
}
function PurposeRow({
  unit,
  approve,
  propose,
  row,
  onHold,
}: Access & { row: DeductionPurpose; onHold: (busy: boolean) => void }) {
  const write = useCashWrite<DeductionPurpose>(unit, undefined, onHold);
  const status = {
    active: m.purpose_status_active(),
    proposed: m.purpose_status_proposed(),
    deactivated: m.purpose_status_deactivated(),
    rejected: m.purpose_status_rejected(),
  };
  const action = {
    activate: m.purpose_action_activate(),
    deactivate: m.purpose_action_deactivate(),
    reactivate: m.purpose_action_reactivate(),
  };
  const change = row.status === "active" ? requestPurposeDeactivation : requestPurposeReactivation;
  return (
    <Card className="grid gap-3 p-4">
      <strong className="wrap-anywhere">{row.name}</strong>
      <p>
        {status[row.status]} · {row.maxAmount ? formatRupiah(row.maxAmount) : m.purpose_no_limit()}
      </p>
      {row.pendingAction && (
        <p>
          {action[row.pendingAction]} · {m.purpose_waiting_principal()}
        </p>
      )}
      {row.decisionReason && <p className="wrap-anywhere">{row.decisionReason}</p>}
      {propose &&
        !row.pendingAction &&
        (row.status === "active" || row.status === "deactivated") && (
          <Confirm
            label={row.status === "active" ? action.deactivate : action.reactivate}
            busy={write.busy}
            submit={() => write.send((headers) => saved(change(row.id, { headers })), row.version)}
          />
        )}
      {approve && row.pendingAction && (
        <div className="flex flex-wrap gap-2">
          <Confirm
            label={m.approvals_action_approve()}
            busy={write.busy}
            submit={() =>
              write.send((headers) => saved(approvePurposeChange(row.id, { headers })), row.version)
            }
          />
          <Confirm
            label={m.approvals_action_reject()}
            reason
            busy={write.busy}
            submit={(reason) =>
              write.send(
                (headers) => saved(rejectPurposeChange(row.id, { reason }, { headers })),
                row.version,
              )
            }
          />
        </div>
      )}
      <CashWriteState write={write} />
    </Card>
  );
}

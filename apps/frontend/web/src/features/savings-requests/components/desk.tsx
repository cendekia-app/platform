import { ApiError } from "@cendekia/api-client";
import {
  approveDeduction,
  declineDeduction,
  approveWithdrawal,
  declineWithdrawal,
  getDeduction,
  getWithdrawal,
  type Deduction,
  type Withdrawal,
} from "@cendekia/api-client/finance";
import { listStudentGuardians } from "@cendekia/api-client/people";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { PinInput, PIN_LENGTH } from "@cendekia/ui/components/pin-input";
import { Select } from "@cendekia/ui/components/select";
import { useQueryClient } from "@tanstack/react-query";
import { useRef, useState } from "react";

import { pinLockedText, unitZoneQuery } from "~/lib/pin-lock";

import { useRequestList } from "../hooks/use-request-list";
import { ListState } from "./controls";

type Props = { unit: string; row: Deduction | Withdrawal; withdrawal?: boolean };
export function Desk({ unit, row, withdrawal, canApprove }: Props & { canApprove: boolean }) {
  const [failed, setFailed] = useState(false);
  async function receipt() {
    setFailed(false);
    try {
      const get = withdrawal ? getWithdrawal : getDeduction;
      const result = await get(row.id, {
        headers: { "X-Unit-ID": unit, Accept: "application/pdf" },
      });
      if (!(result.data instanceof Blob)) throw new Error("Missing PDF");
      const link = document.createElement("a");
      link.href = URL.createObjectURL(result.data);
      link.download = row.id + ".pdf";
      link.click();
      setTimeout(() => URL.revokeObjectURL(link.href), 60000);
    } catch {
      setFailed(true);
    }
  }
  if (row.status === "approved")
    return (
      <>
        <Button onClick={() => void receipt()}>{m.withdrawal_print_receipt()}</Button>
        {failed && <p role="alert">{m.error_unexpected()}</p>}
      </>
    );
  if (row.status !== "pending_approval" || !canApprove) return null;
  return <Decision unit={unit} row={row} withdrawal={withdrawal} />;
}

function Decision({ unit, row, withdrawal }: Props) {
  const links = useRequestList(unit, "guardians-" + row.studentId, (params, options) =>
    listStudentGuardians(row.studentId, params, options),
  );
  const [guardianId, choose] = useState("");
  const [pin, setPin] = useState("");
  const [busy, setBusy] = useState(false);
  const [failure, setFailure] = useState("");
  const client = useQueryClient();
  const attempt = useRef<{ approve: boolean; guardianId: string; key: string } | null>(null);
  // Keep only a retry key after a lost response. Never pass the PIN to a mutation cache.
  async function decide(approve: boolean) {
    if (!navigator.onLine || busy || pin.length !== PIN_LENGTH || !guardianId) {
      setPin("");
      setFailure(m.error_unexpected());
      return;
    }
    setBusy(true);
    setPin("");
    setFailure("");
    if (attempt.current?.approve !== approve || attempt.current.guardianId !== guardianId)
      attempt.current = { approve, guardianId, key: crypto.randomUUID() };
    const headers = {
      "X-Unit-ID": unit,
      "If-Match": '"' + row.version + '"',
      "Idempotency-Key": attempt.current.key,
    };
    const submit = withdrawal
      ? approve
        ? approveWithdrawal
        : declineWithdrawal
      : approve
        ? approveDeduction
        : declineDeduction;
    try {
      await submit(row.id, { guardianId, pin, channel: "teller_pin" }, { headers });
      await client.invalidateQueries({ queryKey: ["cash", unit] });
    } catch (error) {
      if (error instanceof ApiError && error.lockedUntil) {
        const zone = await client.fetchQuery(unitZoneQuery(unit)).catch(() => "Asia/Jakarta");
        setFailure(pinLockedText(error.lockedUntil, zone));
      } else {
        setFailure(error instanceof ApiError ? error.title : m.error_unexpected());
      }
    } finally {
      setBusy(false);
    }
  }
  const disabled = busy || pin.length !== PIN_LENGTH || !guardianId;
  return (
    <fieldset className="grid min-w-0 gap-3" disabled={busy}>
      <Field label={m.withdrawal_party_guardian()}>
        <Select
          disabled={busy}
          value={guardianId || undefined}
          onValueChange={(id) => {
            choose(id);
            setPin("");
          }}
          options={links.items
            .filter((g) => (!g.authorityStatus || g.authorityStatus === "verified") && !g.endedAt)
            .map((g) => ({ value: g.guardianId, label: g.guardianName ?? g.guardianId }))}
        />
      </Field>
      <ListState query={links.query} />
      {guardianId && (
        <>
          <p>{m.withdrawal_pin_hand_device()}</p>
          <PinInput
            label={m.withdrawal_pin_label()}
            pin={pin}
            invalid={!!failure}
            hint={null}
            onChange={setPin}
          />
          <div className="grid grid-cols-3 gap-2">
            {[1, 2, 3, 4, 5, 6, 7, 8, 9, 0].map((n) => (
              <button
                type="button"
                className="min-h-16 rounded-lg border text-xl"
                key={n}
                onClick={() => setPin((v) => (v + n).slice(0, PIN_LENGTH))}
              >
                {n}
              </button>
            ))}
            <button
              type="button"
              className="col-span-2 min-h-16 rounded-lg border"
              onClick={() => setPin((v) => v.slice(0, -1))}
            >
              ⌫
            </button>
          </div>
          <Button disabled={disabled} onClick={() => void decide(true)}>
            {m.approvals_action_approve()}
          </Button>
          <Button disabled={disabled} onClick={() => void decide(false)}>
            {m.withdrawal_pin_decline()}
          </Button>
        </>
      )}
      {failure && <p role="alert">{failure}</p>}
    </fieldset>
  );
}

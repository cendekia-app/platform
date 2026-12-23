import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { Field } from "@cendekia/ui/components/field";
import { PinLocked, PinSummary } from "@cendekia/ui/components/pin-dialog";
import { PIN_LENGTH, PinInput } from "@cendekia/ui/components/pin-input";
import { Select } from "@cendekia/ui/components/select";
import { Skeleton, SkeletonGroup } from "@cendekia/ui/components/skeleton";
import { DeviceMobileIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { ErrorState } from "~/components/states/error-state";
import { pinLockedText, unitZoneQuery } from "~/lib/pin-lock";

import { useDeskDecision, useGuardians, type DeskState } from "../hooks/use-withdrawals";
import type { Guardian, WithdrawalRequest } from "../model/withdrawal-repository";

type Props = {
  unit: string;
  request: WithdrawalRequest;
  demoPinHint?: string | undefined;
  onClose: () => void;
  onDecided: (request: WithdrawalRequest) => void;
};

/**
 * Desk approval (spec 0013 UX-002, UX-003): staff review the request, then hand the device to the guardian, who types
 * a masked 6-digit PIN. A refusal needs the guardian's PIN too.
 */
export function GuardianPinDialog({ unit, request, demoPinHint, onClose, onDecided }: Props) {
  const flow = usePinFlow(unit, request, onDecided);
  const { approve, desk, guardian, handed, locked, sending } = flow;
  const zone = useQuery({ ...unitZoneQuery(unit), enabled: locked });
  const timeZone = zone.data ?? "Asia/Jakarta";

  return (
    <Dialog open onOpenChange={(open) => !open && !sending && onClose()}>
      <DialogContent size="sm">
        <Heading locked={locked} handed={handed} guardian={guardian?.name ?? ""} />
        <DialogBody>
          {locked ? (
            <PinLocked
              heading={lockedHeading(desk.state, timeZone)}
              hint={m.withdrawal_pin_locked_hint()}
            />
          ) : (
            <div className="flex flex-col gap-4">
              <Summary request={request} approve={approve} />
              {!handed && <GuardianPicker flow={flow} />}
              {handed && desk.state.kind === "unknown" && (
                <Unknown onCheck={() => void flow.check()} />
              )}
              {handed && (
                <fieldset disabled={sending}>
                  <PinInput
                    label={m.withdrawal_pin_label()}
                    pin={flow.pin}
                    invalid={desk.state.kind === "refused"}
                    hint={pinHint(desk.state, demoPinHint)}
                    onChange={(digits) => void flow.type(digits)}
                  />
                </fieldset>
              )}
            </div>
          )}
        </DialogBody>
        <Footer flow={flow} onClose={onClose} />
      </DialogContent>
    </Dialog>
  );
}

function usePinFlow(unit: string, request: WithdrawalRequest, onDecided: Props["onDecided"]) {
  const guardians = useGuardians(unit, request.studentId);
  const desk = useDeskDecision(unit);
  const [chosen, setChosen] = useState("");
  const [handoff, setHandoff] = useState<{ approve: boolean; guardian: Guardian } | null>(null);
  const [pin, setPin] = useState("");
  const [missing, setMissing] = useState(false);

  const selectedId = chosen || (guardians.data?.length === 1 ? guardians.data[0]!.id : "");
  const selectedGuardian = guardians.data?.find((item) => item.id === selectedId);
  // Keep the handed-off guardian fixed while on the PIN step so a background refetch cannot clear it.
  const guardian = handoff?.guardian ?? selectedGuardian;
  const guardianId = handoff?.guardian.id ?? selectedId;
  const approve = handoff?.approve ?? true;
  const handed = handoff !== null;

  const hand = (decision: boolean) => {
    if (!selectedGuardian) {
      setMissing(true);
      return;
    }
    setHandoff({ approve: decision, guardian: selectedGuardian });
    setPin("");
    desk.reset();
  };
  const back = () => {
    setHandoff(null);
    setPin("");
  };
  const type = async (digits: string) => {
    setPin(digits);
    if (digits.length < PIN_LENGTH || !handoff) return;
    setPin("");
    const done = await desk.decide(request, handoff.approve, handoff.guardian.id, digits);
    if (done) onDecided(done);
  };
  const check = async () => {
    const done = await desk.check(request.id);
    if (done) onDecided(done);
  };

  return {
    guardians,
    desk,
    guardian,
    guardianId,
    choose: setChosen,
    approve,
    handed,
    pin,
    missing,
    locked: desk.state.kind === "refused" && desk.state.locked,
    sending: desk.state.kind === "sending",
    hand,
    back,
    type,
    check,
  };
}

type Flow = ReturnType<typeof usePinFlow>;

function lockedHeading(state: DeskState, timeZone: string): string {
  if (state.kind === "refused" && state.lockedUntil) {
    const until = new Date(state.lockedUntil);
    if (!Number.isNaN(until.getTime())) {
      return pinLockedText(state.lockedUntil, timeZone);
    }
  }
  return m.withdrawal_pin_locked_heading();
}

function pinHint(state: DeskState, demoPinHint: string | undefined) {
  if (state.kind === "refused") return state.message;
  return demoPinHint ? m.withdrawal_pin_demo_hint({ pin: demoPinHint }) : null;
}

function Heading({
  locked,
  handed,
  guardian,
}: {
  locked: boolean;
  handed: boolean;
  guardian: string;
}) {
  if (locked) {
    return (
      <DialogHeader>
        <DialogTitle>{m.withdrawal_pin_locked_title()}</DialogTitle>
      </DialogHeader>
    );
  }
  return (
    <DialogHeader>
      <DialogTitle>
        {handed ? m.withdrawal_pin_entry_title() : m.withdrawal_pin_review_title()}
      </DialogTitle>
      <DialogDescription>
        {handed ? m.withdrawal_pin_entry_desc({ guardian }) : m.withdrawal_pin_review_desc()}
      </DialogDescription>
    </DialogHeader>
  );
}

function Summary({ request, approve }: { request: WithdrawalRequest; approve: boolean }) {
  // A refusal moves no money, so the balance stays as it is.
  const after =
    request.balance === null ? "-" : formatRupiah(request.balance - (approve ? request.amount : 0));
  return (
    <PinSummary
      items={[
        [
          m.withdrawal_col_student(),
          [request.student, request.className].filter(Boolean).join(", "),
        ],
        [
          m.withdrawal_pin_for(),
          approve ? m.withdrawal_pin_for_cash() : m.withdrawal_pin_decline(),
        ],
        [m.withdrawal_form_amount(), formatRupiah(request.amount)],
        [m.withdrawal_fact_balance_after(), after],
        [m.withdrawal_party_requester(), request.requester ?? "-"],
      ]}
    />
  );
}

function GuardianPicker({ flow }: { flow: Flow }) {
  const { guardians, guardian, guardianId } = flow;
  if (guardians.isPending) {
    return (
      <SkeletonGroup>
        <Skeleton className="h-10" />
      </SkeletonGroup>
    );
  }
  if (guardians.isError) return <ErrorState onRetry={() => void guardians.refetch()} />;
  if (guardians.data.length === 0) {
    return (
      <p role="alert" className="text-sm text-destructive-ink">
        {m.withdrawal_no_guardian()}
      </p>
    );
  }
  return (
    <>
      <Field
        label={m.withdrawal_party_guardian()}
        error={flow.missing && !guardianId ? m.withdrawal_need_guardian() : undefined}
      >
        <Select
          value={guardianId || undefined}
          onValueChange={flow.choose}
          options={guardians.data.map((item) => ({ value: item.id, label: item.name }))}
        />
      </Field>
      {guardian && !guardian.authorityKnown && (
        <p className="text-sm text-muted-foreground">{m.withdrawal_authority_unknown()}</p>
      )}
    </>
  );
}

function Unknown({ onCheck }: { onCheck: () => void }) {
  return (
    <div role="alert" className="rounded-lg bg-subtle p-3 text-sm">
      <p className="font-medium">{m.withdrawal_unknown_title()}</p>
      <p className="text-muted-foreground">{m.withdrawal_unknown_body()}</p>
      <Button className="mt-2" onClick={onCheck}>
        {m.withdrawal_check_status()}
      </Button>
    </div>
  );
}

function Footer({ flow, onClose }: { flow: Flow; onClose: () => void }) {
  if (flow.locked) {
    return (
      <DialogFooter>
        <Button className="sm:ml-auto" onClick={onClose}>
          {m.withdrawal_pin_close()}
        </Button>
      </DialogFooter>
    );
  }
  if (flow.handed) {
    return (
      <DialogFooter>
        <Button variant="ghost" className="sm:ml-auto" disabled={flow.sending} onClick={flow.back}>
          {m.withdrawal_pin_back()}
        </Button>
      </DialogFooter>
    );
  }
  return (
    <DialogFooter>
      <Button variant="ghost" onClick={onClose}>
        {m.withdrawal_form_cancel()}
      </Button>
      <Button variant="danger" onClick={() => flow.hand(false)}>
        {m.withdrawal_pin_decline()}
      </Button>
      <Button variant="primary" className="sm:ml-auto" onClick={() => flow.hand(true)}>
        <DeviceMobileIcon aria-hidden />
        {m.withdrawal_pin_hand_device()}
      </Button>
    </DialogFooter>
  );
}

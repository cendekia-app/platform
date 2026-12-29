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
import { ErrorState } from "@cendekia/ui/components/error-state";
import { Field } from "@cendekia/ui/components/field";
import { PinLocked, PinSummary } from "@cendekia/ui/components/pin-dialog";
import { PIN_LENGTH } from "@cendekia/ui/components/pin-input";
import { Select } from "@cendekia/ui/components/select";
import { Skeleton, SkeletonGroup } from "@cendekia/ui/components/skeleton";
import { DeviceMobileIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useEffect, useRef, useState } from "react";

import { PinForget, PinKeypad } from "~/components/flow/pin-keypad";
import { asTimeZone, pinLockedText, unitZoneQuery } from "~/lib/pin-lock";

import { deskCopy } from "./desk-copy";
import type { DeskPort, DeskRequest, Guardian } from "./desk-request";
import { useDeskDecision, useGuardians, type DeskState } from "./use-desk";

type Port = Pick<DeskPort, "get" | "guardians" | "decide" | "demoPinHint">;

type Props = {
  unit: string;
  request: DeskRequest;
  port: Port;
  /** What the guardian confirms when the money is theirs already, so there is nothing to refuse (spec 0029). */
  payment?: readonly (readonly [string, string])[];
  onClose: () => void;
  onDecided: (request: DeskRequest) => void;
};

/**
 * Desk approval (spec 0013 UX-002, UX-003): staff review the request, then hand the device to the guardian, who types
 * a masked 6-digit PIN on the shared 64 px keypad. A refusal needs the guardian's PIN too.
 */
export function GuardianPinDialog({ unit, request, port, payment, onClose, onDecided }: Props) {
  const flow = usePinFlow(unit, port, request, onDecided);
  const { approve, desk, guardian, handed, locked, sending, unknown } = flow;
  const zone = useQuery(unitZoneQuery(unit));
  const timeZone = asTimeZone(zone.data);
  const blockDismiss = sending || unknown;

  return (
    <Dialog open onOpenChange={(open) => !open && !blockDismiss && onClose()}>
      <DialogContent
        size="sm"
        onInteractOutside={(event) => event.preventDefault()}
        onEscapeKeyDown={(event) => {
          if (blockDismiss) event.preventDefault();
        }}
        onKeyDown={(event) => {
          if (
            handed &&
            !locked &&
            !sending &&
            (event.key === "Backspace" || /^\d$/.test(event.key))
          ) {
            event.preventDefault();
            void flow.key(event.key);
          }
        }}
      >
        <Heading locked={locked} handed={handed} guardian={guardian?.name ?? ""} />
        <DialogBody>
          {locked ? (
            <PinLocked
              heading={lockedHeading(desk.state, timeZone)}
              hint={m.withdrawal_pin_locked_hint()}
            />
          ) : (
            <div className="flex flex-col gap-4">
              {payment ? (
                <PinSummary items={payment} />
              ) : (
                <Summary request={request} approve={approve} />
              )}
              {!handed && <GuardianPicker flow={flow} />}
              {handed && unknown && (
                <Unknown
                  body={payment ? m.payout_unknown_body() : deskCopy(request.kind).unknown()}
                  onCheck={() => void flow.check()}
                />
              )}
              {handed && (
                <>
                  <PinForget key={flow.round + "-" + flow.presses} forget={flow.forget} />
                  <PinKeypad
                    label={m.withdrawal_pin_label()}
                    count={flow.pin.length}
                    disabled={sending}
                    invalid={desk.state.kind === "refused"}
                    hint={pinHint(desk.state, port.demoPinHint)}
                    onKey={(k) => void flow.key(k)}
                    onClear={flow.clear}
                  />
                </>
              )}
            </div>
          )}
        </DialogBody>
        <Footer flow={flow} mayDecline={!payment} onClose={onClose} />
      </DialogContent>
    </Dialog>
  );
}

function usePinFlow(unit: string, port: Port, request: DeskRequest, onDecided: Props["onDecided"]) {
  const guardians = useGuardians(unit, request.studentId, port);
  const desk = useDeskDecision(unit, port);
  const [chosen, setChosen] = useState("");
  const [handoff, setHandoff] = useState<{ approve: boolean; guardian: Guardian } | null>(null);
  const [pin, setPin] = useState("");
  const pinRef = useRef("");
  const [round, setRound] = useState(0);
  const [presses, setPresses] = useState(0);
  const [missing, setMissing] = useState(false);

  useEffect(
    () => () => {
      pinRef.current = "";
    },
    [],
  );

  const selectedId = chosen || (guardians.data?.length === 1 ? guardians.data[0]!.id : "");
  const selectedGuardian = guardians.data?.find((item) => item.id === selectedId);
  // Keep the handed-off guardian fixed while on the PIN step so a background refetch cannot clear it.
  const guardian = handoff?.guardian ?? selectedGuardian;
  const guardianId = handoff?.guardian.id ?? selectedId;
  const approve = handoff?.approve ?? true;
  const handed = handoff !== null;
  const sending = desk.state.kind === "sending";
  const unknown = desk.state.kind === "unknown";

  const resetPin = () => {
    pinRef.current = "";
    setPin("");
  };
  const hand = (decision: boolean) => {
    if (!selectedGuardian) {
      setMissing(true);
      return;
    }
    setHandoff({ approve: decision, guardian: selectedGuardian });
    resetPin();
    setRound((value) => value + 1);
    desk.reset();
  };
  const back = () => {
    if (sending || unknown) return;
    setHandoff(null);
    resetPin();
  };
  const forget = () => {
    resetPin();
    if (!unknown && !sending) setHandoff(null);
  };
  const clear = () => {
    if (sending) return;
    resetPin();
    setPresses((value) => value + 1);
  };
  const key = async (input: string) => {
    if (sending || !handoff) return;
    setPresses((value) => value + 1);
    if (input === "Backspace") {
      pinRef.current = pinRef.current.slice(0, -1);
      setPin(pinRef.current);
      return;
    }
    if (!/^\d$/.test(input)) return;
    const next = (pinRef.current + input).slice(0, PIN_LENGTH);
    if (next.length < PIN_LENGTH) {
      pinRef.current = next;
      setPin(next);
      return;
    }
    resetPin();
    const done = await desk.decide(request, handoff.approve, handoff.guardian.id, next);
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
    round,
    presses,
    missing,
    locked: desk.state.kind === "refused" && desk.state.locked,
    sending,
    unknown,
    hand,
    back,
    forget,
    clear,
    key,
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

function Summary({ request, approve }: { request: DeskRequest; approve: boolean }) {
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
          approve ? (request.purpose ?? m.withdrawal_pin_for_cash()) : m.withdrawal_pin_decline(),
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

function Unknown({ body, onCheck }: { body: string; onCheck: () => void }) {
  return (
    <div role="alert" className="rounded-lg bg-subtle p-3 text-sm">
      <p className="font-medium">{m.withdrawal_unknown_title()}</p>
      <p className="text-muted-foreground">{body}</p>
      <Button className="mt-2 pointer-coarse:min-h-11" onClick={onCheck}>
        {m.withdrawal_check_status()}
      </Button>
    </div>
  );
}

function Footer({
  flow,
  mayDecline,
  onClose,
}: {
  flow: Flow;
  mayDecline: boolean;
  onClose: () => void;
}) {
  if (flow.locked) {
    return (
      <DialogFooter>
        <Button className="sm:ml-auto pointer-coarse:min-h-11" onClick={onClose}>
          {m.withdrawal_pin_close()}
        </Button>
      </DialogFooter>
    );
  }
  if (flow.handed) {
    if (flow.unknown) return null;
    return (
      <DialogFooter>
        <Button
          variant="ghost"
          className="sm:ml-auto pointer-coarse:min-h-11"
          disabled={flow.sending}
          onClick={flow.back}
        >
          {m.withdrawal_pin_back()}
        </Button>
      </DialogFooter>
    );
  }
  return (
    <DialogFooter>
      <Button variant="ghost" className="pointer-coarse:min-h-11" onClick={onClose}>
        {m.withdrawal_form_cancel()}
      </Button>
      {mayDecline && (
        <Button
          variant="danger"
          className="pointer-coarse:min-h-11"
          loading={flow.guardians.isPending}
          onClick={() => flow.hand(false)}
        >
          {m.withdrawal_pin_decline()}
        </Button>
      )}
      <Button
        variant="primary"
        className="sm:ml-auto pointer-coarse:min-h-11"
        loading={flow.guardians.isPending}
        onClick={() => flow.hand(true)}
      >
        <DeviceMobileIcon aria-hidden />
        {m.withdrawal_pin_hand_device()}
      </Button>
    </DialogFooter>
  );
}

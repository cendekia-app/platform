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
import { useState } from "react";

import { ErrorState } from "~/components/states/error-state";

import { useDeskDecision, useGuardians } from "../hooks/use-withdrawals";
import type { WithdrawalRequest } from "../model/withdrawal-repository";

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
  const guardians = useGuardians(unit, request.studentId);
  const desk = useDeskDecision(unit);
  const [chosen, setChosen] = useState("");
  const [approve, setApprove] = useState(true);
  const [handed, setHanded] = useState(false);
  const [pin, setPin] = useState("");
  const [missing, setMissing] = useState(false);

  const guardianId = chosen || (guardians.data?.length === 1 ? guardians.data[0]!.id : "");
  const guardian = guardians.data?.find((item) => item.id === guardianId);
  const locked = desk.state.kind === "refused" && desk.state.locked;
  const sending = desk.state.kind === "sending";

  const hand = (decision: boolean) => {
    if (!guardianId) {
      setMissing(true);
      return;
    }
    setApprove(decision);
    setHanded(true);
    setPin("");
    desk.reset();
  };

  const type = async (digits: string) => {
    setPin(digits);
    if (digits.length < PIN_LENGTH) return;
    setPin("");
    const done = await desk.decide(request, approve, guardianId, digits);
    if (done) onDecided(done);
  };

  const check = async () => {
    const done = await desk.check(request.id);
    if (done) onDecided(done);
  };

  const balanceAfter =
    request.balance === null ? "-" : formatRupiah(request.balance - request.amount);

  return (
    <Dialog open onOpenChange={(open) => !open && !sending && onClose()}>
      <DialogContent size="sm">
        <DialogHeader>
          <DialogTitle>
            {locked
              ? m.withdrawal_pin_locked_title()
              : handed
                ? m.withdrawal_pin_entry_title()
                : m.withdrawal_pin_review_title()}
          </DialogTitle>
          {!locked && (
            <DialogDescription>
              {handed
                ? m.withdrawal_pin_entry_desc({ guardian: guardian?.name ?? "" })
                : m.withdrawal_pin_review_desc()}
            </DialogDescription>
          )}
        </DialogHeader>
        <DialogBody>
          {locked ? (
            <PinLocked
              heading={m.withdrawal_pin_locked_heading()}
              hint={m.withdrawal_pin_locked_hint()}
            />
          ) : (
            <div className="flex flex-col gap-4">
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
                  [m.withdrawal_fact_balance_after(), balanceAfter],
                  [m.withdrawal_party_requester(), request.requester ?? "-"],
                ]}
              />
              {!handed &&
                (guardians.isPending ? (
                  <SkeletonGroup>
                    <Skeleton className="h-10" />
                  </SkeletonGroup>
                ) : guardians.isError ? (
                  <ErrorState onRetry={() => void guardians.refetch()} />
                ) : guardians.data.length === 0 ? (
                  <p role="alert" className="text-sm text-destructive-ink">
                    {m.withdrawal_no_guardian()}
                  </p>
                ) : (
                  <Field
                    label={m.withdrawal_party_guardian()}
                    error={missing && !guardianId ? m.withdrawal_need_guardian() : undefined}
                  >
                    <Select
                      value={guardianId || undefined}
                      onValueChange={setChosen}
                      options={guardians.data.map((item) => ({
                        value: item.id,
                        label: item.name,
                      }))}
                    />
                  </Field>
                ))}
              {handed && desk.state.kind === "unknown" && (
                <div role="alert" className="rounded-lg bg-subtle p-3 text-sm">
                  <p className="font-medium">{m.withdrawal_unknown_title()}</p>
                  <p className="text-muted-foreground">{m.withdrawal_unknown_body()}</p>
                  <Button className="mt-2" onClick={() => void check()}>
                    {m.withdrawal_check_status()}
                  </Button>
                </div>
              )}
              {handed && (
                <fieldset disabled={sending}>
                  <PinInput
                    label={m.withdrawal_pin_label()}
                    pin={pin}
                    invalid={desk.state.kind === "refused"}
                    hint={
                      desk.state.kind === "refused"
                        ? desk.state.message
                        : demoPinHint
                          ? m.withdrawal_pin_demo_hint({ pin: demoPinHint })
                          : null
                    }
                    onChange={(digits) => void type(digits)}
                  />
                </fieldset>
              )}
            </div>
          )}
        </DialogBody>
        <DialogFooter>
          {locked ? (
            <Button className="sm:ml-auto" onClick={onClose}>
              {m.withdrawal_pin_close()}
            </Button>
          ) : handed ? (
            <Button
              variant="ghost"
              className="sm:ml-auto"
              disabled={sending}
              onClick={() => {
                setHanded(false);
                setPin("");
              }}
            >
              {m.withdrawal_pin_back()}
            </Button>
          ) : (
            <>
              <Button variant="ghost" onClick={onClose}>
                {m.withdrawal_form_cancel()}
              </Button>
              <Button variant="danger" onClick={() => hand(false)}>
                {m.withdrawal_pin_decline()}
              </Button>
              <Button variant="primary" className="sm:ml-auto" onClick={() => hand(true)}>
                {m.withdrawal_pin_hand_device()}
              </Button>
            </>
          )}
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import {
  PinFooter,
  PinLocked,
  type PinStep as Step,
  PinSummary,
} from "@cendekia/ui/components/pin-dialog";
import { PIN_LENGTH, PinInput } from "@cendekia/ui/components/pin-input";
import { useState } from "react";

import type { Decision, DeductionPinResult, DeductionRequest } from "../model/deduction-repository";

type Props = {
  request: DeductionRequest;
  open: boolean;
  initialAttempts: number;
  maxAttempts: number;
  demoPinHint?: string;
  onOpenChange: (open: boolean) => void;
  onVerify: (pin: string, decision: Decision) => DeductionPinResult;
  onApproved: (request: DeductionRequest) => void;
  onDeclined: (request: DeductionRequest) => void;
};

export function DeductionPinDialog({
  request,
  open,
  initialAttempts,
  maxAttempts,
  demoPinHint,
  onOpenChange,
  onVerify,
  onApproved,
  onDeclined,
}: Props) {
  const [step, setStep] = useState<Step>(initialAttempts === 0 ? "locked" : "review");
  const [pin, setPin] = useState("");
  const [invalid, setInvalid] = useState(false);
  const [attemptsLeft, setAttemptsLeft] = useState(initialAttempts);
  const [decision, setDecision] = useState<Decision>("approve");
  const [insufficient, setInsufficient] = useState(false);
  const chooseStep = (next: Step, action: Decision = "approve") => {
    setDecision(action);
    setPin("");
    setInvalid(false);
    setInsufficient(false);
    setStep(next);
  };

  const handleOpenChange = (nextOpen: boolean) => {
    onOpenChange(nextOpen);
    if (!nextOpen) {
      chooseStep(attemptsLeft === 0 ? "locked" : "review");
    }
  };

  const handlePinChange = (digits: string) => {
    setPin(digits);
    setInvalid(false);
    if (digits.length < PIN_LENGTH) return;

    const result = onVerify(digits, decision);
    if (result.ok) {
      if (decision === "decline") onDeclined(request);
      else onApproved(request);
      handleOpenChange(false);
      return;
    }
    if (result.reason === "insufficient") {
      chooseStep("review");
      setInsufficient(true);
      return;
    }
    setAttemptsLeft(result.attemptsLeft);
    setInvalid(true);
    setPin("");
    if (result.locked) setStep("locked");
  };

  const title =
    step === "review"
      ? m.deduction_pin_review_title()
      : step === "pin"
        ? decision === "decline"
          ? m.deduction_pin_decline_title()
          : m.deduction_pin_entry_title()
        : m.deduction_pin_locked_title();
  const description =
    step === "review"
      ? m.deduction_pin_review_desc()
      : step === "pin"
        ? m.deduction_pin_entry_desc({ guardian: request.guardian })
        : undefined;

  return (
    <Dialog open={open} onOpenChange={handleOpenChange}>
      <DialogContent size="sm">
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
          {description ? <DialogDescription>{description}</DialogDescription> : null}
        </DialogHeader>
        <DialogBody>
          {insufficient && <p role="alert">{m.deduction_insufficient()}</p>}
          {step === "review" && <ReviewSummary request={request} />}
          {step === "pin" && (
            <PinInput
              label={m.deduction_pin_label()}
              pin={pin}
              invalid={invalid}
              hint={
                attemptsLeft < maxAttempts
                  ? m.deduction_pin_wrong({ left: attemptsLeft })
                  : demoPinHint
                    ? m.deduction_pin_demo_hint({ pin: demoPinHint })
                    : null
              }
              onChange={handlePinChange}
              groupFocus
            />
          )}
          {step === "locked" && (
            <PinLocked
              heading={m.deduction_pin_locked_heading()}
              hint={m.deduction_pin_locked_hint()}
            />
          )}
        </DialogBody>
        <DialogFooter>
          <PinFooter
            labels={{
              cancel: m.deduction_form_cancel(),
              handDevice: m.deduction_pin_hand_device(),
              decline: m.deduction_pin_decline(),
              back: m.deduction_pin_back(),
              close: m.deduction_pin_close(),
            }}
            step={step}
            onClose={() => handleOpenChange(false)}
            onStepChange={chooseStep}
            onDecline={decision === "decline" ? undefined : () => chooseStep("pin", "decline")}
          />
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

function ReviewSummary({ request }: { request: DeductionRequest }) {
  const items = [
    [m.deduction_col_student(), `${request.student}, ${request.classCode}`],
    [m.deduction_pin_for(), request.purpose],
    [m.deduction_col_amount(), formatRupiah(request.amount)],
    [m.deduction_fact_balance_after(), formatRupiah(request.balance - request.amount)],
    [m.deduction_party_guardian(), request.guardian],
  ] as const;

  return <PinSummary items={items} />;
}

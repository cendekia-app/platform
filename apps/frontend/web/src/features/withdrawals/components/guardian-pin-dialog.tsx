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

import {
  balanceAfterWithdrawal,
  type PinVerificationResult,
  type WithdrawalRequest,
} from "../model/withdrawal-repository";

type Props = {
  request: WithdrawalRequest;
  open: boolean;
  maxAttempts: number;
  demoPinHint?: string;
  onOpenChange: (open: boolean) => void;
  onVerify: (pin: string) => PinVerificationResult;
  onApproved: (request: WithdrawalRequest) => void;
  onDeclined: (request: WithdrawalRequest) => void;
};

/**
 * Desk approval (spec 0013 UX-002, UX-003): staff review the request, then hand the device to the
 * guardian, who enters a masked 6-digit PIN. Staff never see the digits.
 */
export function GuardianPinDialog({
  request,
  open,
  maxAttempts,
  demoPinHint,
  onOpenChange,
  onVerify,
  onApproved,
  onDeclined,
}: Props) {
  const [step, setStep] = useState<Step>("review");
  const [pin, setPin] = useState("");
  const [invalid, setInvalid] = useState(false);
  const [attemptsLeft, setAttemptsLeft] = useState(maxAttempts);

  const handleOpenChange = (nextOpen: boolean) => {
    onOpenChange(nextOpen);
    if (!nextOpen) {
      setStep("review");
      setPin("");
      setInvalid(false);
    }
  };

  const handlePinChange = (digits: string) => {
    setPin(digits);
    setInvalid(false);
    if (digits.length < PIN_LENGTH) return;

    const result = onVerify(digits);
    if (result.ok) {
      onApproved(request);
      handleOpenChange(false);
      return;
    }
    setAttemptsLeft(result.attemptsLeft);
    setInvalid(true);
    setPin("");
    if (result.locked) setStep("locked");
  };

  const title =
    step === "review"
      ? m.withdrawal_pin_review_title()
      : step === "pin"
        ? m.withdrawal_pin_entry_title()
        : m.withdrawal_pin_locked_title();
  const description =
    step === "review"
      ? m.withdrawal_pin_review_desc()
      : step === "pin"
        ? m.withdrawal_pin_entry_desc({ guardian: request.guardian })
        : undefined;

  return (
    <Dialog open={open} onOpenChange={handleOpenChange}>
      <DialogContent size="sm">
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
          {description ? <DialogDescription>{description}</DialogDescription> : null}
        </DialogHeader>
        <DialogBody>
          {step === "review" && <ReviewSummary request={request} />}
          {step === "pin" && (
            <PinInput
              label={m.withdrawal_pin_label()}
              pin={pin}
              invalid={invalid}
              hint={
                attemptsLeft < maxAttempts
                  ? m.withdrawal_pin_wrong({ left: attemptsLeft })
                  : demoPinHint
                    ? m.withdrawal_pin_demo_hint({ pin: demoPinHint })
                    : null
              }
              onChange={handlePinChange}
            />
          )}
          {step === "locked" && (
            <PinLocked
              heading={m.withdrawal_pin_locked_heading()}
              hint={m.withdrawal_pin_locked_hint()}
            />
          )}
        </DialogBody>
        <DialogFooter>
          <PinFooter
            labels={{
              cancel: m.withdrawal_form_cancel(),
              handDevice: m.withdrawal_pin_hand_device(),
              decline: m.withdrawal_pin_decline(),
              back: m.withdrawal_pin_back(),
              close: m.withdrawal_pin_close(),
            }}
            step={step}
            onClose={() => handleOpenChange(false)}
            onStepChange={setStep}
            onDecline={() => {
              onDeclined(request);
              handleOpenChange(false);
            }}
          />
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

function ReviewSummary({ request }: { request: WithdrawalRequest }) {
  const items = [
    [m.withdrawal_col_student(), `${request.student}, ${request.classCode}`],
    [m.withdrawal_pin_for(), m.withdrawal_pin_for_cash()],
    [m.withdrawal_form_amount(), formatRupiah(request.amount)],
    [m.withdrawal_fact_balance_after(), formatRupiah(balanceAfterWithdrawal(request))],
    [m.withdrawal_party_guardian(), request.guardian],
  ] as const;

  return <PinSummary items={items} />;
}

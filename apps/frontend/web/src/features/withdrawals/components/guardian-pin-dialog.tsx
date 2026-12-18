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
import { cn } from "@cendekia/ui/lib/utils";
import { DevicePhoneMobileIcon, LockClosedIcon } from "@heroicons/react/24/outline";
import { useState } from "react";

import {
  balanceAfterWithdrawal,
  type PinVerificationResult,
  type WithdrawalRequest,
} from "../model/withdrawal-repository";

type Step = "review" | "pin" | "locked";

const PIN_LENGTH = 6;
const PIN_SLOTS = [0, 1, 2, 3, 4, 5] as const;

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

  const handlePinChange = (raw: string) => {
    const digits = raw.replace(/\D/g, "").slice(0, PIN_LENGTH);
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
            <MaskedPinEntry
              pin={pin}
              invalid={invalid}
              attemptsLeft={attemptsLeft}
              maxAttempts={maxAttempts}
              demoPinHint={demoPinHint}
              onChange={handlePinChange}
            />
          )}
          {step === "locked" && (
            <div className="flex flex-col items-center gap-3 py-4 text-center">
              <span className="grid size-10 place-items-center rounded-lg bg-muted text-muted-foreground">
                <LockClosedIcon className="size-5" aria-hidden />
              </span>
              <p className="text-sm font-medium">{m.withdrawal_pin_locked_heading()}</p>
              <p className="text-sm text-muted-foreground">{m.withdrawal_pin_locked_hint()}</p>
            </div>
          )}
        </DialogBody>
        <DialogFooter>
          <PinFooter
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
  const rows = [
    [m.withdrawal_col_student(), `${request.student}, ${request.classCode}`],
    [m.withdrawal_pin_for(), m.withdrawal_pin_for_cash()],
    [m.withdrawal_form_amount(), formatRupiah(request.amount)],
    [m.withdrawal_fact_balance_after(), formatRupiah(balanceAfterWithdrawal(request))],
    [m.withdrawal_party_guardian(), request.guardian],
  ] as const;

  return (
    <dl className="divide-y rounded-lg bg-subtle text-sm">
      {rows.map(([label, value]) => (
        <div key={label} className="flex items-center justify-between gap-4 px-4 py-2.5">
          <dt className="text-muted-foreground">{label}</dt>
          <dd className="text-right font-medium tabular">{value}</dd>
        </div>
      ))}
    </dl>
  );
}

function MaskedPinEntry({
  pin,
  invalid,
  attemptsLeft,
  maxAttempts,
  demoPinHint,
  onChange,
}: {
  pin: string;
  invalid: boolean;
  attemptsLeft: number;
  maxAttempts: number;
  demoPinHint?: string;
  onChange: (value: string) => void;
}) {
  return (
    <div className="flex flex-col items-center gap-3 py-2">
      <div className="relative w-full">
        <div aria-hidden className="grid grid-cols-6 gap-2">
          {PIN_SLOTS.map((index) => {
            const filled = index < pin.length;
            const active = index === Math.min(pin.length, PIN_LENGTH - 1);
            return (
              <span
                key={index}
                className={cn(
                  "flex h-12 items-center justify-center rounded-md bg-card text-xl font-semibold shadow-control transition-shadow duration-150",
                  invalid ? "shadow-danger-ring" : active && "shadow-focus",
                )}
              >
                {filled ? "•" : ""}
              </span>
            );
          })}
        </div>
        <input
          type="password"
          inputMode="numeric"
          autoComplete="one-time-code"
          maxLength={PIN_LENGTH}
          aria-label={m.withdrawal_pin_label()}
          aria-invalid={invalid || undefined}
          value={pin}
          onChange={(event) => onChange(event.target.value)}
          className="absolute inset-0 size-full cursor-text opacity-0"
        />
      </div>
      <p className="text-sm text-muted-foreground" aria-live="polite">
        {attemptsLeft < maxAttempts
          ? m.withdrawal_pin_wrong({ left: attemptsLeft })
          : demoPinHint
            ? m.withdrawal_pin_demo_hint({ pin: demoPinHint })
            : null}
      </p>
    </div>
  );
}

function PinFooter({
  step,
  onClose,
  onStepChange,
  onDecline,
}: {
  step: Step;
  onClose: () => void;
  onStepChange: (step: Step) => void;
  onDecline: () => void;
}) {
  if (step === "review") {
    return (
      <>
        <Button variant="ghost" onClick={onClose}>
          {m.withdrawal_form_cancel()}
        </Button>
        <Button variant="primary" className="sm:ml-auto" onClick={() => onStepChange("pin")}>
          <DevicePhoneMobileIcon />
          {m.withdrawal_pin_hand_device()}
        </Button>
      </>
    );
  }
  if (step === "pin") {
    return (
      <>
        <Button variant="danger" onClick={onDecline}>
          {m.withdrawal_pin_decline()}
        </Button>
        <Button variant="ghost" className="sm:ml-auto" onClick={() => onStepChange("review")}>
          {m.withdrawal_pin_back()}
        </Button>
      </>
    );
  }
  return (
    <Button variant="secondary" className="sm:ml-auto" onClick={onClose}>
      {m.withdrawal_pin_close()}
    </Button>
  );
}

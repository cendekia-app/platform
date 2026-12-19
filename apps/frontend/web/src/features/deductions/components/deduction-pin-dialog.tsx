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

import type { Decision, DeductionPinResult, DeductionRequest } from "../model/deduction-repository";

type Step = "review" | "pin" | "locked";

const PIN_LENGTH = 6;
const PIN_SLOTS = [0, 1, 2, 3, 4, 5] as const;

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

  const handlePinChange = (raw: string) => {
    const digits = raw.replace(/\D/g, "").slice(0, PIN_LENGTH);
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
              <p className="text-sm font-medium">{m.deduction_pin_locked_heading()}</p>
              <p className="text-sm text-muted-foreground">{m.deduction_pin_locked_hint()}</p>
            </div>
          )}
        </DialogBody>
        <DialogFooter>
          <PinFooter
            step={step}
            onClose={() => handleOpenChange(false)}
            onStepChange={chooseStep}
            declining={decision === "decline"}
            onDecline={() => chooseStep("pin", "decline")}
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

  return (
    <dl className="divide-y rounded-lg bg-subtle text-sm">
      {items.map(([label, value]) => (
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
      <div className="relative w-full rounded-md focus-within:shadow-focus">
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
          aria-label={m.deduction_pin_label()}
          aria-invalid={invalid || undefined}
          value={pin}
          onChange={(event) => onChange(event.target.value)}
          className="absolute inset-0 size-full cursor-text opacity-0"
        />
      </div>
      <p className="text-sm text-muted-foreground" aria-live="polite">
        {attemptsLeft < maxAttempts
          ? m.deduction_pin_wrong({ left: attemptsLeft })
          : demoPinHint
            ? m.deduction_pin_demo_hint({ pin: demoPinHint })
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
  declining,
}: {
  step: Step;
  onClose: () => void;
  onStepChange: (step: Step) => void;
  onDecline: () => void;
  declining: boolean;
}) {
  if (step === "review") {
    return (
      <>
        <Button variant="ghost" onClick={onClose}>
          {m.deduction_form_cancel()}
        </Button>
        <Button variant="primary" className="sm:ml-auto" onClick={() => onStepChange("pin")}>
          <DevicePhoneMobileIcon />
          {m.deduction_pin_hand_device()}
        </Button>
      </>
    );
  }
  if (step === "pin") {
    return (
      <>
        {!declining && (
          <Button variant="danger" onClick={onDecline}>
            {m.deduction_pin_decline()}
          </Button>
        )}
        <Button variant="ghost" className="sm:ml-auto" onClick={() => onStepChange("review")}>
          {m.deduction_pin_back()}
        </Button>
      </>
    );
  }
  return (
    <Button variant="secondary" className="sm:ml-auto" onClick={onClose}>
      {m.deduction_pin_close()}
    </Button>
  );
}

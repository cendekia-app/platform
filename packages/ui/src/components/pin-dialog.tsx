import { DevicePhoneMobileIcon, LockClosedIcon } from "@heroicons/react/24/outline";

import { Button } from "./button";

export type PinStep = "review" | "pin" | "locked";

export function PinSummary({ items }: { items: readonly (readonly [string, string])[] }) {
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

export function PinLocked({ heading, hint }: { heading: string; hint: string }) {
  return (
    <div className="flex flex-col items-center gap-3 py-4 text-center">
      <span className="grid size-10 place-items-center rounded-lg bg-muted text-muted-foreground">
        <LockClosedIcon className="size-5" aria-hidden />
      </span>
      <p className="text-sm font-medium">{heading}</p>
      <p className="text-sm text-muted-foreground">{hint}</p>
    </div>
  );
}

export function PinFooter({
  step,
  onClose,
  onStepChange,
  onDecline,
  labels,
}: {
  step: PinStep;
  onClose: () => void;
  onStepChange: (step: PinStep) => void;
  onDecline?: () => void;
  labels: { cancel: string; handDevice: string; decline: string; back: string; close: string };
}) {
  if (step === "review") {
    return (
      <>
        <Button variant="ghost" onClick={onClose}>
          {labels.cancel}
        </Button>
        <Button variant="primary" className="sm:ml-auto" onClick={() => onStepChange("pin")}>
          <DevicePhoneMobileIcon />
          {labels.handDevice}
        </Button>
      </>
    );
  }
  if (step === "pin") {
    return (
      <>
        {onDecline && (
          <Button variant="danger" onClick={onDecline}>
            {labels.decline}
          </Button>
        )}
        <Button variant="ghost" className="sm:ml-auto" onClick={() => onStepChange("review")}>
          {labels.back}
        </Button>
      </>
    );
  }
  return (
    <Button variant="secondary" className="sm:ml-auto" onClick={onClose}>
      {labels.close}
    </Button>
  );
}

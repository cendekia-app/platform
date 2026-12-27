import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { PIN_LENGTH } from "@cendekia/ui/components/pin-input";
import { cn } from "@cendekia/ui/lib/utils";
import { BackspaceIcon } from "@phosphor-icons/react";
import { useEffect, useEffectEvent } from "react";

const IDLE_MS = 60_000;
const KEYS = ["1", "2", "3", "4", "5", "6", "7", "8", "9"];
const SLOTS = ["a", "b", "c", "d", "e", "f"];

/** Calls `forget` 60 seconds after it appears and as soon as the page is hidden; a new key press replaces it. */
export function PinForget({ forget }: { forget: () => void }) {
  const run = useEffectEvent(forget);
  useEffect(() => {
    const hidden = () => {
      if (document.hidden) run();
    };
    const timer = setTimeout(() => run(), IDLE_MS);
    document.addEventListener("visibilitychange", hidden);
    return () => {
      clearTimeout(timer);
      document.removeEventListener("visibilitychange", hidden);
    };
  }, []);
  return null;
}

/**
 * Shared masked 6-digit PIN keypad with 64 px touch keys and no text input, so the browser never offers
 * autocomplete or stores digits. Used for both guardian PIN setup/reset and desk approval.
 */
export function PinKeypad({
  count,
  disabled = false,
  invalid = false,
  label,
  hint,
  onKey,
  onClear,
}: {
  count: number;
  disabled?: boolean;
  invalid?: boolean;
  label?: string;
  hint?: string | null;
  onKey: (key: string) => void;
  onClear: () => void;
}) {
  const keyClass = "h-16 w-full text-xl tabular-nums";
  const digit = (value: string) => (
    <Button
      key={value}
      type="button"
      disabled={disabled}
      className={keyClass}
      onClick={() => onKey(value)}
    >
      {value}
    </Button>
  );
  return (
    <fieldset
      disabled={disabled}
      data-invalid={invalid ? "true" : undefined}
      className="grid gap-3"
    >
      {label && (
        <legend className="mb-1 w-full text-center text-sm font-medium text-foreground">
          {label}
        </legend>
      )}
      <div aria-hidden className="flex justify-center gap-3">
        {SLOTS.slice(0, PIN_LENGTH).map((slot, index) => (
          <span
            key={slot}
            className={cn(
              "size-4 rounded-full border",
              invalid ? "border-destructive" : "border-border-strong",
              index < count && (invalid ? "bg-destructive" : "bg-primary"),
            )}
          />
        ))}
      </div>
      <output className="sr-only">{m.family_pin_filled({ count })}</output>
      {hint && (
        <p
          role={invalid ? "alert" : undefined}
          className={cn(
            "text-center text-xs",
            invalid ? "text-destructive-ink" : "text-muted-foreground",
          )}
        >
          {hint}
        </p>
      )}
      <div className="grid grid-cols-3 gap-2">
        {KEYS.map(digit)}
        <Button type="button" disabled={disabled} className="h-16 w-full" onClick={onClear}>
          {m.family_pin_clear()}
        </Button>
        {digit("0")}
        <Button
          type="button"
          disabled={disabled}
          className={keyClass}
          aria-label={m.family_pin_delete()}
          onClick={() => onKey("Backspace")}
        >
          <BackspaceIcon aria-hidden />
        </Button>
      </div>
    </fieldset>
  );
}

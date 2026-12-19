import { useId } from "react";

import { cn } from "../lib/utils";

export const PIN_LENGTH = 6;
const PIN_SLOTS = [0, 1, 2, 3, 4, 5] as const;

type PinInputProps = {
  label: string;
  pin: string;
  invalid: boolean;
  hint: string | null;
  groupFocus?: boolean;
  onChange: (digits: string) => void;
};

export function PinInput({ label, pin, invalid, hint, groupFocus, onChange }: PinInputProps) {
  const hintId = useId();
  return (
    <div className="flex flex-col items-center gap-3 py-2">
      <div className={cn("relative w-full", groupFocus && "rounded-md focus-within:shadow-focus")}>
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
          aria-label={label}
          aria-invalid={invalid || undefined}
          aria-describedby={hintId}
          value={pin}
          onChange={(event) => onChange(event.target.value.replace(/\D/g, "").slice(0, PIN_LENGTH))}
          className="absolute inset-0 size-full cursor-text opacity-0"
        />
      </div>
      <p id={hintId} className="text-sm text-muted-foreground" aria-live="polite">
        {hint}
      </p>
    </div>
  );
}

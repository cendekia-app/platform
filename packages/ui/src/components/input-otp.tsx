import { OTPInput, OTPInputContext, REGEXP_ONLY_DIGITS } from "input-otp";
import { type ComponentProps, createContext, use, useMemo } from "react";

import { cn } from "../lib/utils";

const InvalidContext = createContext(false);

/**
 * One-time code field (`input-otp`): one real input under the boxes so paste, SMS and email autofill, password
 * managers, and screen readers treat the code as a single value.
 */
export function InputOTP({
  className,
  containerClassName,
  invalid,
  ...props
}: ComponentProps<typeof OTPInput> & { invalid?: boolean }) {
  const isInvalid = useMemo(() => Boolean(invalid), [invalid]);
  return (
    <InvalidContext value={isInvalid}>
      <OTPInput
        inputMode="numeric"
        autoComplete="one-time-code"
        pattern={REGEXP_ONLY_DIGITS}
        aria-invalid={invalid || undefined}
        containerClassName={cn(
          "flex w-full items-center gap-2 has-disabled:opacity-50",
          containerClassName,
        )}
        className={cn("disabled:cursor-not-allowed", className)}
        {...props}
      />
    </InvalidContext>
  );
}

export function InputOTPGroup({ className, ...props }: ComponentProps<"div">) {
  return (
    <div
      data-slot="input-otp-group"
      className={cn("flex flex-1 items-center gap-2", className)}
      {...props}
    />
  );
}

export function InputOTPSlot({
  index,
  className,
  ...props
}: ComponentProps<"div"> & { index: number }) {
  const { slots } = use(OTPInputContext);
  const invalid = use(InvalidContext);
  const { char, hasFakeCaret, isActive } = slots[index] ?? {};
  return (
    <div
      data-slot="input-otp-slot"
      data-active={isActive || undefined}
      className={cn(
        "relative flex h-12 min-w-0 flex-1 items-center justify-center rounded-md bg-card text-lg font-semibold tabular shadow-control transition-shadow duration-150",
        invalid ? "shadow-danger-ring" : "data-active:z-10 data-active:shadow-focus",
        className,
      )}
      {...props}
    >
      {char}
      {hasFakeCaret && (
        <span className="pointer-events-none absolute inset-0 flex items-center justify-center">
          <span className="h-5 w-px animate-caret bg-foreground" />
        </span>
      )}
    </div>
  );
}

/** The dash between the two halves of a six-digit code, making it easier to read back. */
export function InputOTPSeparator(props: ComponentProps<"hr">) {
  return (
    <hr
      data-slot="input-otp-separator"
      className="h-0.5 w-2.5 shrink-0 rounded-full border-0 bg-border-strong"
      {...props}
    />
  );
}

/** Six digits as two groups of three: the common layout for email, authenticator, and guardian PIN codes. */
export function SixDigitCode(
  props: Omit<ComponentProps<typeof InputOTP>, "maxLength" | "render" | "children">,
) {
  return (
    <InputOTP maxLength={6} {...props}>
      <InputOTPGroup>
        {[0, 1, 2].map((i) => (
          <InputOTPSlot key={i} index={i} />
        ))}
      </InputOTPGroup>
      <InputOTPSeparator />
      <InputOTPGroup>
        {[3, 4, 5].map((i) => (
          <InputOTPSlot key={i} index={i} />
        ))}
      </InputOTPGroup>
    </InputOTP>
  );
}

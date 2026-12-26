import { cn } from "@cendekia/ui/lib/utils";
import { AnimatePresence, useReducedMotion } from "motion/react";
import * as motion from "motion/react-m";
import { useEffect, useRef, useState, type ComponentProps } from "react";

const PATTERNS = {
  numbers: /^[0-9]$/,
  letters: /^[a-zA-Z]$/,
  both: /^[a-zA-Z0-9]$/,
} as const;

const RING = {
  idle: "focus-visible:ring-2 focus-visible:ring-ring/50",
  success: "",
  error: "ring-2 ring-destructive/70 delay-150",
} as const;

const SIZES = {
  sm: {
    box: "size-10 rounded-lg",
    text: "text-base",
    caret: "h-5",
    gap: "gap-1.5",
    px: 40,
    radius: 8,
  },
  md: {
    box: "size-12 rounded-xl",
    text: "text-lg",
    caret: "h-6",
    gap: "gap-2",
    px: 48,
    radius: 12,
  },
  lg: {
    box: "size-14 rounded-2xl",
    text: "text-xl",
    caret: "h-7",
    gap: "gap-2.5",
    px: 56,
    radius: 16,
  },
} as const;

const SLOT_CLASS =
  "bg-muted text-foreground text-center font-medium text-transparent caret-transparent outline-none transition-shadow duration-200 selection:bg-transparent disabled:cursor-not-allowed disabled:opacity-50";

const ROLL_SPRING = { type: "spring", stiffness: 500, damping: 34 } as const;
const CARET_SPRING = { type: "spring", stiffness: 500, damping: 40 } as const;
const BLINK = {
  duration: 1.1,
  times: [0, 0.5, 0.5, 1],
  repeat: Infinity,
  ease: "linear" as const,
};

const ROLL = {
  initial: { y: "110%" },
  exit: (cleared: boolean) => ({ y: cleared ? "110%" : "-110%" }),
};

const SHAKE = [0, -5, 4, -2, 0];

const toSlots = (code: string, length: number) => Array.from({ length }, (_, i) => code[i] ?? "");

export type OtpStatus = "idle" | "success" | "error";

export type OtpInputProps = Omit<ComponentProps<"div">, "onChange" | "value" | "defaultValue"> & {
  length?: number;
  value?: string;
  defaultValue?: string;
  onChange?: (value: string) => void;
  onComplete?: (value: string) => void;
  type?: keyof typeof PATTERNS;
  size?: keyof typeof SIZES;
  status?: OtpStatus;
  mask?: boolean;
  disabled?: boolean;
  autoFocus?: boolean;
  slotClassName?: string;
};

type OtpCellProps = {
  index: number;
  length: number;
  slot: string;
  numeric: boolean;
  mask: boolean;
  disabled?: boolean;
  status: OtpStatus;
  scale: (typeof SIZES)[keyof typeof SIZES];
  cleared: boolean;
  reduceMotion: boolean;
  slotClassName?: string;
  setCellRef: (el: HTMLDivElement | null) => void;
  setInputRef: (el: HTMLInputElement | null) => void;
  onChange: (raw: string) => void;
  onKeyDown: (event: React.KeyboardEvent<HTMLInputElement>) => void;
  onPaste: (event: React.ClipboardEvent<HTMLInputElement>) => void;
  onPointerDown: (event: React.PointerEvent<HTMLInputElement>) => void;
};

function OtpCell({
  index,
  length,
  slot,
  numeric,
  mask,
  disabled,
  status,
  scale,
  cleared,
  reduceMotion,
  slotClassName,
  setCellRef,
  setInputRef,
  onChange,
  onKeyDown,
  onPaste,
  onPointerDown,
}: OtpCellProps) {
  return (
    <div
      ref={setCellRef}
      data-slot="otp-input-cell"
      data-filled={Boolean(slot)}
      className="relative"
    >
      <input
        ref={setInputRef}
        data-slot="otp-input-slot"
        data-filled={Boolean(slot)}
        value={slot}
        onChange={(event) => onChange(event.target.value)}
        onKeyDown={onKeyDown}
        onPaste={onPaste}
        onPointerDown={onPointerDown}
        onFocus={(event) => event.target.select()}
        type={mask ? "password" : "text"}
        inputMode={numeric ? "numeric" : "text"}
        autoCapitalize={numeric ? undefined : "characters"}
        autoComplete={index === 0 ? "one-time-code" : "off"}
        disabled={disabled}
        aria-label={`${numeric ? "Digit" : "Karakter"} ${index + 1} dari ${length}`}
        className={cn(SLOT_CLASS, scale.box, scale.text, RING[status], slotClassName)}
      />

      <AnimatePresence>
        {status === "success" && (
          <motion.svg
            aria-hidden
            data-slot="otp-input-ring"
            viewBox={`0 0 ${scale.px} ${scale.px}`}
            exit={{ opacity: 0 }}
            transition={{ duration: 0.15 }}
            className="pointer-events-none absolute inset-0 size-full"
          >
            <motion.rect
              x={1}
              y={1}
              width={scale.px - 2}
              height={scale.px - 2}
              rx={scale.radius - 1}
              fill="none"
              stroke="var(--success)"
              strokeWidth={2}
              initial={reduceMotion ? false : { pathLength: 0 }}
              animate={{ pathLength: 1 }}
              transition={
                reduceMotion
                  ? { duration: 0 }
                  : { duration: 0.45, ease: "easeOut", delay: 0.15 + index * 0.05 }
              }
            />
          </motion.svg>
        )}
      </AnimatePresence>

      <span className="pointer-events-none absolute inset-0 grid place-items-center overflow-hidden">
        <AnimatePresence initial={false} custom={cleared}>
          {slot && (
            <motion.span
              key={slot}
              custom={cleared}
              variants={ROLL}
              initial={reduceMotion ? false : "initial"}
              animate={{ y: 0 }}
              exit={reduceMotion ? { opacity: 0 } : "exit"}
              transition={reduceMotion ? { duration: 0 } : ROLL_SPRING}
              data-slot="otp-input-char"
              className={cn("font-semibold text-foreground", scale.text)}
            >
              {mask ? "•" : slot}
            </motion.span>
          )}
        </AnimatePresence>
      </span>
    </div>
  );
}

/**
 * Multi-slot OTP or PIN input with optional masking, paste/autofill, keyboard navigation,
 * and status feedback (`idle` | `success` | `error`).
 */
export function OtpInput({
  length = 6,
  value,
  defaultValue = "",
  onChange,
  onComplete,
  type = "numbers",
  size = "md",
  status = "idle",
  mask = false,
  disabled,
  autoFocus,
  className,
  slotClassName,
  ...props
}: OtpInputProps) {
  const ctrl = useOtpController({
    length,
    value,
    defaultValue,
    onChange,
    onComplete,
    type,
    autoFocus,
  });
  const numeric = type === "numbers";
  const scale = SIZES[size];
  const caretVisible = ctrl.focused !== null && !ctrl.slots[ctrl.focused];

  return (
    <div
      data-slot="otp-input"
      data-status={status}
      className={cn("relative inline-flex", className)}
      {...props}
    >
      <OtpRow
        slots={ctrl.slots}
        length={length}
        numeric={numeric}
        mask={mask}
        disabled={disabled}
        status={status}
        scale={scale}
        cleared={ctrl.cleared}
        reduceMotion={ctrl.reduceMotion}
        caretVisible={caretVisible}
        caretX={ctrl.caretX}
        slotClassName={slotClassName}
        inputs={ctrl.inputs}
        cells={ctrl.cells}
        onFocusSlot={(index) => {
          const cell = ctrl.cells.current[index];
          ctrl.setFocused(index);
          if (cell) ctrl.setCaretX(cell.offsetLeft + cell.offsetWidth / 2);
        }}
        onBlurRow={() => ctrl.setFocused(null)}
        onChange={ctrl.handleChange}
        onKeyDown={ctrl.handleKeyDown}
        onPaste={ctrl.handlePaste}
        onPointerDown={ctrl.handlePointerDown}
      />
    </div>
  );
}

function useOtpController({
  length,
  value,
  defaultValue,
  onChange,
  onComplete,
  type,
  autoFocus,
}: {
  length: number;
  value?: string;
  defaultValue: string;
  onChange?: (value: string) => void;
  onComplete?: (value: string) => void;
  type: keyof typeof PATTERNS;
  autoFocus?: boolean;
}) {
  const [uncontrolled, setUncontrolled] = useState(() => toSlots(defaultValue, length));
  const [cleared, setCleared] = useState(false);
  const [focused, setFocused] = useState<number | null>(null);
  const [caretX, setCaretX] = useState(0);
  const inputs = useRef<(HTMLInputElement | null)[]>([]);
  const cells = useRef<(HTMLDivElement | null)[]>([]);
  const editingAt = useRef<number | null>(null);
  const reduceMotion = useReducedMotion() ?? false;

  useEffect(() => {
    if (autoFocus) inputs.current[0]?.focus();
  }, [autoFocus]);

  const slots =
    value === undefined
      ? Array.from({ length }, (_, i) => uncontrolled[i] ?? "")
      : toSlots(value, length);

  const commit = (next: string[]) => {
    if (value === undefined) setUncontrolled(next);
    const code = next.join("");
    onChange?.(code);
    if (next.every(Boolean)) onComplete?.(code);
  };

  const focusAt = (index: number) => {
    const input = inputs.current[Math.min(Math.max(index, 0), length - 1)];
    input?.focus();
    input?.select();
  };

  const fill = (index: number, chars: string[]) => {
    const room = Math.min(chars.length, length - index);
    const next = [...slots];
    chars.slice(0, room).forEach((char, i) => {
      next[index + i] = char;
    });
    setCleared(false);
    commit(next);
    editingAt.current = null;
    focusAt(index + room);
  };

  const handleChange = (index: number, raw: string) => {
    const chars = filterOtpChars(raw, type);
    if (!chars.length) return;
    const typed = resolveSingleTyped(chars, slots[index]);
    if (typed === undefined) {
      fill(index, chars);
      return;
    }
    if (slots.every(Boolean) && editingAt.current !== index) return;
    setCleared(false);
    commit(slots.map((slot, i) => (i === index ? typed : slot)));
    editingAt.current = null;
    focusAt(index + 1);
  };

  const handleKeyDown = (index: number, event: React.KeyboardEvent<HTMLInputElement>) => {
    if (event.key === "ArrowLeft") {
      event.preventDefault();
      editingAt.current = Math.max(index - 1, 0);
      focusAt(index - 1);
    } else if (event.key === "ArrowRight") {
      event.preventDefault();
      editingAt.current = Math.min(index + 1, length - 1);
      focusAt(index + 1);
    } else if (event.key === "Backspace") {
      event.preventDefault();
      setCleared(true);
      const target = slots[index] ? index : index > 0 ? index - 1 : -1;
      if (target < 0) return;
      commit(slots.map((slot, i) => (i === target ? "" : slot)));
      if (!slots[index]) focusAt(target);
    }
  };

  const handlePaste = (index: number, event: React.ClipboardEvent<HTMLInputElement>) => {
    event.preventDefault();
    const pasted = filterOtpChars(event.clipboardData.getData("text"), type);
    if (pasted.length) fill(index, pasted);
  };

  const handlePointerDown = (index: number, event: React.PointerEvent<HTMLInputElement>) => {
    const firstEmpty = slots.findIndex((slot) => !slot);
    const target = firstEmpty === -1 ? index : Math.min(index, firstEmpty);
    editingAt.current = target;
    if (target === index) return;
    event.preventDefault();
    focusAt(target);
  };

  return {
    slots,
    cleared,
    focused,
    setFocused,
    caretX,
    setCaretX,
    inputs,
    cells,
    reduceMotion,
    handleChange,
    handleKeyDown,
    handlePaste,
    handlePointerDown,
  };
}

function filterOtpChars(raw: string, type: keyof typeof PATTERNS) {
  return raw.split("").filter((char) => PATTERNS[type].test(char));
}

function resolveSingleTyped(chars: string[], currentSlot: string | undefined) {
  if (chars.length === 1) return chars[0];
  if (chars.length === 2 && chars[0] === currentSlot) return chars[1];
  return undefined;
}

function OtpRow({
  slots,
  length,
  numeric,
  mask,
  disabled,
  status,
  scale,
  cleared,
  reduceMotion,
  caretVisible,
  caretX,
  slotClassName,
  inputs,
  cells,
  onFocusSlot,
  onBlurRow,
  onChange,
  onKeyDown,
  onPaste,
  onPointerDown,
}: {
  slots: string[];
  length: number;
  numeric: boolean;
  mask: boolean;
  disabled?: boolean;
  status: OtpStatus;
  scale: (typeof SIZES)[keyof typeof SIZES];
  cleared: boolean;
  reduceMotion: boolean;
  caretVisible: boolean;
  caretX: number;
  slotClassName?: string;
  inputs: React.RefObject<(HTMLInputElement | null)[]>;
  cells: React.RefObject<(HTMLDivElement | null)[]>;
  onFocusSlot: (index: number) => void;
  onBlurRow: () => void;
  onChange: (index: number, raw: string) => void;
  onKeyDown: (index: number, event: React.KeyboardEvent<HTMLInputElement>) => void;
  onPaste: (index: number, event: React.ClipboardEvent<HTMLInputElement>) => void;
  onPointerDown: (index: number, event: React.PointerEvent<HTMLInputElement>) => void;
}) {
  return (
    <motion.div
      onFocus={(event) => {
        const index = inputs.current.indexOf(event.target as HTMLInputElement);
        onFocusSlot(index);
      }}
      onBlur={(event) => {
        const related = event.relatedTarget;
        if (!related || !event.currentTarget.contains(related)) onBlurRow();
      }}
      animate={{ x: status === "error" && !reduceMotion ? SHAKE : 0 }}
      transition={{ duration: 0.32, ease: "easeOut" }}
      data-slot="otp-input-row"
      className={cn("relative flex items-center", scale.gap)}
    >
      {slots.map((slot, index) => (
        <OtpCell
          // oxlint-disable-next-line react/no-array-index-key -- fixed-position OTP slot
          key={index}
          index={index}
          length={length}
          slot={slot}
          numeric={numeric}
          mask={mask}
          disabled={disabled}
          status={status}
          scale={scale}
          cleared={cleared}
          reduceMotion={reduceMotion}
          slotClassName={slotClassName}
          setCellRef={(el) => {
            cells.current[index] = el;
          }}
          setInputRef={(el) => {
            inputs.current[index] = el;
          }}
          onChange={(raw) => onChange(index, raw)}
          onKeyDown={(e) => onKeyDown(index, e)}
          onPaste={(e) => onPaste(index, e)}
          onPointerDown={(e) => onPointerDown(index, e)}
        />
      ))}

      {caretVisible && (
        <motion.span
          aria-hidden
          data-slot="otp-input-caret"
          initial={false}
          animate={{ x: caretX - 1, y: "-50%", opacity: [1, 1, 0, 0] }}
          transition={{
            x: reduceMotion ? { duration: 0 } : CARET_SPRING,
            opacity: BLINK,
          }}
          className={cn(
            "pointer-events-none absolute top-1/2 left-0 w-0.5 rounded-full bg-foreground",
            scale.caret,
          )}
        />
      )}
    </motion.div>
  );
}

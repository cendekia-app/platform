import { m } from "@cendekia/i18n/messages";
import { MinusIcon, PlusIcon } from "@phosphor-icons/react";
import {
  type ComponentProps,
  type FocusEvent,
  type KeyboardEvent,
  type Ref,
  useEffect,
  useRef,
  useState,
} from "react";

import { controlGroupStates } from "../lib/control-states";
import { cn } from "../lib/utils";
import { parseWholeNumber } from "../lib/whole-number";
import { useFieldControl } from "./field";

/**
 * `min` and `max` are the only rules a counter has, so the text constraints (`pattern`, `minLength`, `maxLength`) are
 * left out: they would judge the typed draft while the form receives the committed count.
 */
type NumberInputProps = Omit<
  ComponentProps<"input">,
  | "type"
  | "value"
  | "defaultValue"
  | "onChange"
  | "min"
  | "max"
  | "step"
  | "pattern"
  | "minLength"
  | "maxLength"
> & {
  value: number;
  onValueChange: (value: number) => void;
  min?: number;
  max?: number;
};

/** Hands `node` to a caller's ref, whether it is a callback or an object. */
function setRef(ref: Ref<HTMLInputElement> | undefined, node: HTMLInputElement | null) {
  if (typeof ref === "function") ref(node);
  else if (ref) ref.current = node;
}

/**
 * A whole-number counter for counts that move one at a time (notes in a cash drawer, copies, seats). It is a
 * spinbutton: arrow keys step by one, Home and End jump to `min` and `max`, and typing keeps only the digits. A typed
 * count is held as a draft until the field is left or Enter is pressed, then kept within the limits, so "25" can be
 * typed over "10" when the lowest count is 10. A form receives the committed count from a hidden field, never a draft;
 * the caller's handlers run alongside the control's own and never replace them.
 */
export function NumberInput({
  value,
  onValueChange,
  min = 0,
  max,
  disabled,
  readOnly,
  className,
  onKeyDown,
  onBlur,
  name,
  form,
  ref,
  ...props
}: NumberInputProps) {
  const upper = max ?? Number.MAX_SAFE_INTEGER;
  const locked = disabled || readOnly;
  // The digits being typed and the count they were typed over. They show in place of `value` until committed; a count
  // the caller sets drops them for good, so they never come back when the count returns.
  const [typed, setTyped] = useState<{ text: string; over: number } | null>(null);
  if (typed && typed.over !== value) setTyped(null);
  const draft = typed?.over === value ? typed.text : null;
  const set = (n: number) => {
    setTyped(null);
    if (!locked) onValueChange(Math.min(upper, Math.max(min, n)));
  };
  // A draft outside the limits makes the visible input invalid, so a validating submit stops on what is shown instead
  // of sending the committed count; the message clears once the draft fits or is committed.
  const parsed = draft === null ? null : parseWholeNumber(draft);
  const outside = draft !== null && (parsed === null || parsed < min || parsed > upper);
  const rangeMessage = outside
    ? max === undefined
      ? m.number_at_least({ min })
      : m.number_between({ min, max })
    : "";
  const input = useRef<HTMLInputElement | null>(null);
  useEffect(() => input.current?.setCustomValidity(rangeMessage), [rangeMessage]);
  const commit = () => {
    if (draft !== null) set(parseWholeNumber(draft) ?? value);
  };
  const keys: Record<string, () => void> = {
    ArrowUp: () => set(value + 1),
    ArrowDown: () => set(value - 1),
    Home: () => set(min),
    ...(max !== undefined && { End: () => set(max) }),
  };
  const handleKeyDown = (e: KeyboardEvent<HTMLInputElement>) => {
    onKeyDown?.(e);
    // A key the caller handled, or one that confirms an input method's composition, is not ours.
    if (e.defaultPrevented || e.nativeEvent.isComposing) return;
    // Enter commits the draft and still submits the form.
    if (e.key === "Enter") commit();
    const action = keys[e.key];
    if (!action) return;
    e.preventDefault();
    action();
  };
  const stepButton =
    "grid size-8 shrink-0 place-items-center rounded-xs text-muted-foreground transition-colors outline-none enabled:hover:bg-muted enabled:hover:text-foreground enabled:active:translate-y-px disabled:opacity-40";

  return (
    <>
      <div
        data-slot="number-input"
        className={cn("inline-flex h-9 w-fit items-center p-0.5", controlGroupStates, className)}
      >
        {/* The input steps by keyboard, so the buttons are for pointers and stay out of the tab order. */}
        <button
          type="button"
          tabIndex={-1}
          aria-label={m.number_decrease()}
          disabled={locked || value <= min}
          onClick={() => set(value - 1)}
          className={stepButton}
        >
          <MinusIcon className="size-4" aria-hidden />
        </button>
        <input
          {...useFieldControl(props)}
          ref={(node) => {
            input.current = node;
            setRef(ref, node);
          }}
          role="spinbutton"
          inputMode="numeric"
          autoComplete="off"
          data-numeric
          aria-valuenow={value}
          aria-valuemin={min}
          aria-valuemax={max}
          value={draft ?? value}
          disabled={disabled}
          readOnly={readOnly}
          form={form}
          onChange={(e) => {
            const digits = e.target.value.replace(/\D/g, "");
            const n = parseWholeNumber(digits);
            // A count already within the limits counts at once; any other waits for the commit.
            const counts = n !== null && n >= min && n <= upper && digits !== "";
            setTyped({ text: digits, over: counts ? n : value });
            if (counts) onValueChange(n);
          }}
          onKeyDown={handleKeyDown}
          onBlur={(e: FocusEvent<HTMLInputElement>) => {
            commit();
            onBlur?.(e);
          }}
          className="h-full w-12 min-w-0 bg-transparent text-center font-medium outline-none disabled:cursor-not-allowed"
        />
        <button
          type="button"
          tabIndex={-1}
          aria-label={m.number_increase()}
          disabled={locked || value >= upper}
          onClick={() => set(value + 1)}
          className={stepButton}
        >
          <PlusIcon className="size-4" aria-hidden />
        </button>
      </div>
      {/* Outside the control, so its read-only look follows the visible input alone. */}
      {name !== undefined && (
        <input type="hidden" name={name} form={form} value={value} disabled={disabled} />
      )}
    </>
  );
}

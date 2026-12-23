import { formatNumber } from "@cendekia/i18n";
import { type ComponentProps, useLayoutEffect, useReducer, useRef } from "react";

import { controlGroupStates } from "../lib/control-states";
import { useMergedRefs } from "../lib/merged-refs";
import { cn } from "../lib/utils";
import { caretAfterDigits, editDigits, parseWholeNumber } from "../lib/whole-number";
import { useFieldControl } from "./field";

type RupiahInputProps = Omit<
  ComponentProps<"input">,
  "type" | "value" | "defaultValue" | "onChange"
> & {
  /** Whole rupiah; 0 shows the empty field. */
  value: number;
  onValueChange: (value: number) => void;
};

/**
 * The money field. It holds whole rupiah only and shows them grouped ("1.250.000") behind "Rp" in tabular figures;
 * anything but digits is ignored, so an amount can never carry cents.
 */
export function RupiahInput({ value, onValueChange, className, ref, ...props }: RupiahInputProps) {
  const inputRef = useRef<HTMLInputElement | null>(null);
  // How many digits stood before the caret at the last edit; regrouping moves the caret, so it is put back after them.
  const caretDigits = useRef<number | null>(null);
  const [, rerender] = useReducer((n: number) => n + 1, 0);

  useLayoutEffect(() => {
    const input = inputRef.current;
    if (!input || caretDigits.current === null) return;
    const at = caretAfterDigits(input.value, caretDigits.current);
    caretDigits.current = null;
    input.setSelectionRange(at, at);
  });

  return (
    <div
      data-slot="rupiah-input"
      className={cn(
        "flex h-9 items-center gap-1.5 px-3 pointer-coarse:h-11",
        controlGroupStates,
        className,
      )}
    >
      <span className="shrink-0 text-faint-foreground select-none">Rp</span>
      {/* The caller's props come first, so the digit parsing below can never be replaced. */}
      <input
        {...useFieldControl(props)}
        ref={useMergedRefs(inputRef, ref)}
        type="text"
        inputMode="numeric"
        autoComplete="off"
        placeholder="0"
        data-numeric
        value={value ? formatNumber(value) : ""}
        onChange={(e) => {
          const { value: text, selectionStart } = e.target;
          const { inputType } = e.nativeEvent as InputEvent;
          const edit = editDigits(
            value ? formatNumber(value) : "",
            text,
            selectionStart ?? text.length,
            inputType === "deleteContentForward",
          );
          caretDigits.current = edit.before;
          const n = parseWholeNumber(edit.digits);
          if (n !== null) onValueChange(n);
          // Render even when the amount stays the same, so the caret is put back after React restores the text.
          rerender();
        }}
        className="h-full min-w-0 flex-1 bg-transparent font-medium outline-none placeholder:text-faint-foreground disabled:cursor-not-allowed"
      />
    </div>
  );
}

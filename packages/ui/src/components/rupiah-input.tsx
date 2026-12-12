import { formatNumber } from "@cendekia/i18n";
import type { ComponentProps } from "react";

import { controlGroupStates } from "../lib/control-states";
import { cn } from "../lib/utils";
import { parseWholeNumber } from "../lib/whole-number";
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
export function RupiahInput({ value, onValueChange, className, ...props }: RupiahInputProps) {
  return (
    <div
      data-slot="rupiah-input"
      className={cn("flex h-9 items-center gap-1.5 px-3", controlGroupStates, className)}
    >
      <span className="shrink-0 text-faint-foreground select-none">Rp</span>
      <input
        inputMode="numeric"
        autoComplete="off"
        placeholder="0"
        data-numeric
        value={value ? formatNumber(value) : ""}
        onChange={(e) => {
          const n = parseWholeNumber(e.target.value);
          if (n !== null) onValueChange(n);
        }}
        className="h-full min-w-0 flex-1 bg-transparent font-medium outline-none placeholder:text-faint-foreground disabled:cursor-not-allowed"
        {...useFieldControl(props)}
      />
    </div>
  );
}

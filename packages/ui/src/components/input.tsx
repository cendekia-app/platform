import type { ComponentProps } from "react";

import { controlStates } from "../lib/control-states";
import { cn } from "../lib/utils";
import { useFieldControl } from "./field";

type InputProps = ComponentProps<"input"> & {
  /** One figure in a table to type through: centred, with little room at the sides. */
  cell?: boolean;
  /** Marks a value that is typed but not saved yet. */
  changed?: boolean;
  /** Marks a value someone should look at, such as a score below the passing mark. */
  low?: boolean;
};

/** A single-line text control, 36 px high; inside a Field it takes its label, hint and error from there. */
export function Input({ className, type = "text", cell, changed, low, ...props }: InputProps) {
  return (
    <input
      type={type}
      data-slot="input"
      className={cn(
        "h-9 w-full min-w-0 px-3 pointer-coarse:h-11",
        controlStates,
        cell && "px-1 text-center tabular",
        changed && "bg-primary-soft/60",
        low && "text-warning-ink",
        className,
      )}
      {...useFieldControl(props)}
    />
  );
}

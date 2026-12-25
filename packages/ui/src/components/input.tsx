import type { ComponentProps } from "react";

import { controlStates } from "../lib/control-states";
import { cn } from "../lib/utils";
import { useFieldControl } from "./field";

/** A single-line text control, 36 px high; inside a Field it takes its label, hint and error from there. */
export function Input({ className, type = "text", ...props }: ComponentProps<"input">) {
  return (
    <input
      type={type}
      data-slot="input"
      className={cn("h-9 w-full min-w-0 px-3 pointer-coarse:h-11", controlStates, className)}
      {...useFieldControl(props)}
    />
  );
}

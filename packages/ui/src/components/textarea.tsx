import type { ComponentProps } from "react";

import { controlStates } from "../lib/control-states";
import { cn } from "../lib/utils";
import { useFieldControl } from "./field";

/** Multi-line text with the same states as Input; it grows with its content from three lines. */
export function Textarea({ className, ...props }: ComponentProps<"textarea">) {
  return (
    <textarea
      data-slot="textarea"
      className={cn(
        "field-sizing-content min-h-20 w-full resize-none px-3 py-2",
        controlStates,
        className,
      )}
      {...useFieldControl(props)}
    />
  );
}

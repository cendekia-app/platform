import { CheckIcon, MinusIcon } from "@phosphor-icons/react";
import { Checkbox as CheckboxPrimitive } from "radix-ui";
import type { ComponentProps } from "react";

import { cn } from "../lib/utils";
import { useFieldControl } from "./field";

/** A yes-or-no choice, toggled with Space; `checked="indeterminate"` shows a partly picked group. */
export function Checkbox({ className, ...props }: ComponentProps<typeof CheckboxPrimitive.Root>) {
  return (
    <CheckboxPrimitive.Root
      data-slot="checkbox"
      className={cn(
        "peer relative grid size-4 shrink-0 place-items-center rounded-xs bg-card text-primary-foreground shadow-control transition-shadow outline-none after:absolute after:-inset-3.5",
        "hover:shadow-control-hover focus-visible:shadow-focus",
        "data-[state=checked]:bg-primary data-[state=indeterminate]:bg-primary",
        "aria-invalid:shadow-danger-ring aria-invalid:focus-visible:shadow-danger-ring",
        "disabled:cursor-not-allowed disabled:bg-subtle disabled:opacity-60",
        className,
      )}
      {...useFieldControl(props)}
    >
      <CheckboxPrimitive.Indicator className="group">
        <CheckIcon className="size-3.5 group-data-[state=indeterminate]:hidden" aria-hidden />
        <MinusIcon className="size-3.5 group-data-[state=checked]:hidden" aria-hidden />
      </CheckboxPrimitive.Indicator>
    </CheckboxPrimitive.Root>
  );
}

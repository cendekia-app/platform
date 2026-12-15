import { Switch as SwitchPrimitive } from "radix-ui";
import type { ComponentProps } from "react";

import { cn } from "../lib/utils";
import { useFieldControl } from "./field";

/** An on-off setting that takes effect at once, toggled with Space or Enter; brand blue when on. */
export function Switch({ className, ...props }: ComponentProps<typeof SwitchPrimitive.Root>) {
  return (
    <SwitchPrimitive.Root
      data-slot="switch"
      className={cn(
        "peer relative inline-flex h-5 w-9 shrink-0 items-center rounded-full bg-border-strong p-0.5 transition-colors outline-none after:absolute after:-inset-x-1 after:-inset-y-3",
        "hover:bg-faint-foreground/60 focus-visible:shadow-focus data-[state=checked]:bg-primary",
        "disabled:cursor-not-allowed disabled:opacity-60 aria-invalid:shadow-danger-ring",
        className,
      )}
      {...useFieldControl(props)}
    >
      <SwitchPrimitive.Thumb className="size-4 rounded-full bg-primary-foreground shadow-control transition-transform data-[state=checked]:translate-x-4 rtl:data-[state=checked]:-translate-x-4" />
    </SwitchPrimitive.Root>
  );
}

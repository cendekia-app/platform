import { Popover as PopoverPrimitive } from "radix-ui";
import type { ComponentProps } from "react";

import { cn } from "../lib/utils";

/** A small floating panel anchored to its trigger, for filters and pickers; closes on Escape or outside press. */
export const Popover = PopoverPrimitive.Root;

/** The control that opens a Popover; use `asChild` with a Button. */
export const PopoverTrigger = PopoverPrimitive.Trigger;

/** The popover panel; focus returns to the trigger when it closes. */
export function PopoverContent({
  className,
  sideOffset = 8,
  align = "end",
  collisionPadding = 8,
  ...props
}: ComponentProps<typeof PopoverPrimitive.Content>) {
  return (
    <PopoverPrimitive.Portal>
      <PopoverPrimitive.Content
        data-slot="popover-content"
        sideOffset={sideOffset}
        align={align}
        collisionPadding={collisionPadding}
        className={cn(
          "z-50 max-h-(--radix-popover-content-available-height) max-w-(--radix-popover-content-available-width) origin-(--radix-popover-content-transform-origin) overflow-y-auto rounded-md bg-popover p-4 text-popover-foreground shadow-pop ease-out-quint outline-none data-[state=closed]:animate-out data-[state=closed]:duration-100 data-[state=closed]:fade-out-0 data-[state=open]:animate-in data-[state=open]:duration-200 data-[state=open]:fade-in-0 data-[state=open]:zoom-in-95",
          className,
        )}
        {...props}
      />
    </PopoverPrimitive.Portal>
  );
}

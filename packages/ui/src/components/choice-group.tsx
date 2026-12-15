import { CheckIcon } from "@phosphor-icons/react";
import { RadioGroup as RadioGroupPrimitive } from "radix-ui";
import type { ComponentProps } from "react";

import { cn } from "../lib/utils";
import { useFieldControl, useFieldLabelId } from "./field";

/**
 * Picks one of a short list as full-width rows. Arrow keys move the pick and only the picked row is a tab stop;
 * inside a Field the Field's label names the group.
 */
export function ChoiceGroup({
  className,
  ...props
}: ComponentProps<typeof RadioGroupPrimitive.Root>) {
  const labelId = useFieldLabelId();
  return (
    <RadioGroupPrimitive.Root
      data-slot="choice-group"
      aria-labelledby={labelId}
      className={cn("group flex flex-col gap-1.5", className)}
      {...useFieldControl(props)}
    />
  );
}

/** One option of a ChoiceGroup; its check keeps its space when unpicked, so rows never shift as the pick moves. */
export function ChoiceItem({
  className,
  children,
  ...props
}: ComponentProps<typeof RadioGroupPrimitive.Item>) {
  return (
    <RadioGroupPrimitive.Item
      data-slot="choice-item"
      className={cn(
        "flex min-h-11 w-full items-center gap-3 rounded-md bg-card px-3 py-2.5 text-left text-sm text-foreground shadow-control transition-shadow outline-none",
        "hover:bg-subtle focus-visible:shadow-focus",
        "data-[state=checked]:bg-primary-soft data-[state=checked]:text-primary-ink data-[state=checked]:shadow-selected data-[state=checked]:focus-visible:shadow-focus",
        "group-aria-invalid:shadow-danger-ring",
        "disabled:cursor-not-allowed disabled:bg-subtle disabled:opacity-60",
        className,
      )}
      {...props}
    >
      <span className="min-w-0 flex-1">{children}</span>
      <RadioGroupPrimitive.Indicator
        forceMount
        className="text-primary data-[state=unchecked]:invisible"
      >
        <CheckIcon className="size-4" aria-hidden />
      </RadioGroupPrimitive.Indicator>
    </RadioGroupPrimitive.Item>
  );
}

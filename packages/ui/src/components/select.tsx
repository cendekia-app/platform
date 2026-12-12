import { CaretUpDownIcon, CheckIcon } from "@phosphor-icons/react";
import { Select as SelectPrimitive } from "radix-ui";
import type { ComponentProps, ReactNode } from "react";

import { cn } from "../lib/utils";
import { useFieldControl } from "./field";

/** One choice in a Select; `hint` is a quiet note on the right, such as a count. */
export type SelectOption = {
  value: string;
  label: ReactNode;
  hint?: ReactNode;
  disabled?: boolean;
};

type SelectProps = Omit<ComponentProps<typeof SelectPrimitive.Root>, "children"> &
  Pick<
    ComponentProps<typeof SelectPrimitive.Trigger>,
    "id" | "ref" | "className" | "aria-label" | "aria-describedby"
  > & {
    options: SelectOption[];
    placeholder?: string;
    /** Draws the danger ring and sets `aria-invalid`, like Input. */
    invalid?: boolean;
  };

/**
 * A single choice from a short list, on a 36 px control; the list opens on a popover surface under the trigger.
 * Inside a Field it takes its label, hint and error from there.
 */
export function Select({
  options,
  placeholder,
  invalid,
  id,
  ref,
  className,
  "aria-label": ariaLabel,
  "aria-describedby": ariaDescribedBy,
  ...rootProps
}: SelectProps) {
  const aria = useFieldControl({
    id,
    "aria-describedby": ariaDescribedBy,
    "aria-invalid": invalid || undefined,
  });
  return (
    <SelectPrimitive.Root {...rootProps}>
      <SelectPrimitive.Trigger
        data-slot="select-trigger"
        ref={ref}
        aria-label={ariaLabel}
        {...aria}
        className={cn(
          "flex h-9 w-full items-center gap-2 rounded-sm bg-card px-3 text-left text-sm text-foreground shadow-control transition-shadow outline-none hover:shadow-control-hover focus-visible:shadow-focus disabled:cursor-not-allowed disabled:bg-subtle disabled:opacity-60 data-[placeholder]:text-faint-foreground data-[state=open]:shadow-focus",
          "aria-invalid:shadow-danger-ring aria-invalid:hover:shadow-danger-ring aria-invalid:focus-visible:shadow-danger-ring",
          className,
        )}
      >
        <span className="min-w-0 flex-1 truncate">
          <SelectPrimitive.Value placeholder={placeholder} />
        </span>
        <SelectPrimitive.Icon asChild>
          <CaretUpDownIcon className="size-4 text-faint-foreground" aria-hidden />
        </SelectPrimitive.Icon>
      </SelectPrimitive.Trigger>
      <SelectPrimitive.Portal>
        <SelectPrimitive.Content
          data-slot="select-content"
          position="popper"
          sideOffset={6}
          collisionPadding={8}
          className="z-50 max-h-[min(18rem,var(--radix-select-content-available-height))] max-w-(--radix-select-content-available-width) min-w-(--radix-select-trigger-width) origin-(--radix-select-content-transform-origin) overflow-hidden rounded-md bg-popover p-1 text-popover-foreground shadow-pop ease-out-quint data-[state=closed]:animate-out data-[state=closed]:duration-100 data-[state=closed]:fade-out-0 data-[state=open]:animate-in data-[state=open]:duration-200 data-[state=open]:fade-in-0 data-[state=open]:zoom-in-95"
        >
          <SelectPrimitive.Viewport>
            {options.map((option) => (
              <SelectPrimitive.Item
                key={option.value}
                value={option.value}
                disabled={option.disabled}
                className="flex h-9 cursor-default items-center gap-2 rounded-sm px-2 text-sm text-foreground outline-none select-none data-[disabled]:pointer-events-none data-[disabled]:opacity-50 data-[highlighted]:bg-muted data-[state=checked]:font-semibold"
              >
                <span className="min-w-0 flex-1 truncate">
                  <SelectPrimitive.ItemText>{option.label}</SelectPrimitive.ItemText>
                </span>
                {option.hint && (
                  <span className="text-xs text-faint-foreground">{option.hint}</span>
                )}
                <SelectPrimitive.ItemIndicator>
                  <CheckIcon className="size-4 text-primary" aria-hidden />
                </SelectPrimitive.ItemIndicator>
              </SelectPrimitive.Item>
            ))}
          </SelectPrimitive.Viewport>
        </SelectPrimitive.Content>
      </SelectPrimitive.Portal>
    </SelectPrimitive.Root>
  );
}

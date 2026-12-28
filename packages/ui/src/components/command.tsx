import { MagnifyingGlassIcon } from "@phosphor-icons/react";
import { Command as CommandPrimitive } from "cmdk";
import type { ComponentProps, ReactNode } from "react";

import { cn } from "../lib/utils";

/**
 * A searchable list of commands (cmdk): typing narrows it, arrow keys move, Enter runs the highlighted item. Place it
 * in a Dialog for a command palette. Pass `shouldFilter={false}` when the caller filters the items itself.
 */
export function Command({ className, ...props }: ComponentProps<typeof CommandPrimitive>) {
  return (
    <CommandPrimitive
      data-slot="command"
      className={cn("flex min-h-0 flex-col text-popover-foreground", className)}
      {...props}
    />
  );
}

/**
 * The search field at the top, with its magnifier; the Command's `label` names it for screen readers. `children`
 * follow the field at the end of its row, such as the key that closes the palette.
 */
export function CommandInput({
  className,
  children,
  ...props
}: ComponentProps<typeof CommandPrimitive.Input> & { children?: ReactNode }) {
  return (
    <div className="flex items-center gap-2.5 border-b px-4 transition-colors has-focus-visible:border-primary">
      <MagnifyingGlassIcon className="size-4 shrink-0 text-faint-foreground" aria-hidden />
      <CommandPrimitive.Input
        data-slot="command-input"
        className={cn(
          "h-12 min-w-0 flex-1 bg-transparent text-base outline-none placeholder:text-faint-foreground",
          className,
        )}
        {...props}
      />
      {children}
    </div>
  );
}

/** The scrolling list of groups and items. */
export function CommandList({ className, ...props }: ComponentProps<typeof CommandPrimitive.List>) {
  return (
    <CommandPrimitive.List
      data-slot="command-list"
      className={cn("max-h-88 overflow-y-auto overscroll-contain p-1.5", className)}
      {...props}
    />
  );
}

/** What the list says when nothing matches. */
export function CommandEmpty({
  className,
  ...props
}: ComponentProps<typeof CommandPrimitive.Empty>) {
  return (
    <CommandPrimitive.Empty
      data-slot="command-empty"
      className={cn("py-10 text-center text-sm text-muted-foreground", className)}
      {...props}
    />
  );
}

/** A titled group of items. */
export function CommandGroup({
  className,
  ...props
}: ComponentProps<typeof CommandPrimitive.Group>) {
  return (
    <CommandPrimitive.Group
      data-slot="command-group"
      className={cn(
        "[&_[cmdk-group-heading]]:px-2 [&_[cmdk-group-heading]]:pt-2.5 [&_[cmdk-group-heading]]:pb-1 [&_[cmdk-group-heading]]:text-xs [&_[cmdk-group-heading]]:text-muted-foreground",
        className,
      )}
      {...props}
    />
  );
}

/** One command; `onSelect` runs on click and on Enter while it is highlighted. */
export function CommandItem({ className, ...props }: ComponentProps<typeof CommandPrimitive.Item>) {
  return (
    <CommandPrimitive.Item
      data-slot="command-item"
      className={cn(
        "flex min-h-9 cursor-default items-center gap-2.5 rounded-md px-2 py-1.5 text-sm outline-none select-none data-[disabled=true]:pointer-events-none data-[disabled=true]:opacity-50 data-[selected=true]:bg-muted [&_svg]:size-4 [&_svg]:shrink-0 [&_svg]:text-muted-foreground",
        className,
      )}
      {...props}
    />
  );
}

import { CheckIcon, MinusIcon } from "@phosphor-icons/react";
import { cva, type VariantProps } from "class-variance-authority";
import { DropdownMenu as MenuPrimitive } from "radix-ui";
import type { ComponentProps } from "react";

import { cn } from "../lib/utils";

/** A list of actions or options that opens from a trigger; arrow keys move, Escape closes. */
export const Menu = MenuPrimitive.Root;

/** The control that opens a Menu; use `asChild` with a Button. */
export const MenuTrigger = MenuPrimitive.Trigger;

/** Groups related items without a visible frame; pair with a MenuLabel. */
export const MenuGroup = MenuPrimitive.Group;

/** Holds MenuRadioItems of which exactly one is chosen. */
export const MenuRadioGroup = MenuPrimitive.RadioGroup;

/** The menu panel; focus returns to the trigger when it closes. */
export function MenuContent({
  className,
  sideOffset = 6,
  align = "start",
  collisionPadding = 8,
  ...props
}: ComponentProps<typeof MenuPrimitive.Content>) {
  return (
    <MenuPrimitive.Portal>
      <MenuPrimitive.Content
        data-slot="menu-content"
        sideOffset={sideOffset}
        align={align}
        collisionPadding={collisionPadding}
        className={cn(
          "z-50 max-h-(--radix-dropdown-menu-content-available-height) min-w-56 origin-(--radix-dropdown-menu-content-transform-origin) overflow-y-auto rounded-md bg-popover p-1 text-popover-foreground shadow-pop ease-out-quint outline-none data-[state=closed]:animate-out data-[state=closed]:duration-100 data-[state=closed]:fade-out-0 data-[state=open]:animate-in data-[state=open]:duration-200 data-[state=open]:fade-in-0 data-[state=open]:zoom-in-95",
          className,
        )}
        {...props}
      />
    </MenuPrimitive.Portal>
  );
}

const rowBase =
  "relative flex min-h-11 cursor-default pointer-fine:min-h-9 py-1.5 items-center gap-2 rounded-sm text-sm outline-none select-none data-[disabled]:pointer-events-none data-[disabled]:opacity-50 data-[highlighted]:bg-muted focus-visible:shadow-focus";

const menuItemVariants = cva(
  `${rowBase} px-2 [&_svg]:size-4 [&_svg]:shrink-0 [&_svg]:text-muted-foreground`,
  {
    variants: {
      tone: {
        neutral: "text-foreground",
        danger:
          "text-destructive-ink data-[highlighted]:bg-destructive-soft [&_svg]:text-destructive-ink",
      },
    },
    defaultVariants: { tone: "neutral" },
  },
);

type MenuItemProps = ComponentProps<typeof MenuPrimitive.Item> &
  VariantProps<typeof menuItemVariants>;

/** One action. `tone="danger"` is for an item that deletes or cannot be undone; it sits last, after a separator. */
export function MenuItem({ className, tone, ...props }: MenuItemProps) {
  return (
    <MenuPrimitive.Item
      data-slot="menu-item"
      className={cn(menuItemVariants({ tone }), className)}
      {...props}
    />
  );
}

/** A quiet heading above a MenuGroup. */
export function MenuLabel({ className, ...props }: ComponentProps<typeof MenuPrimitive.Label>) {
  return (
    <MenuPrimitive.Label
      data-slot="menu-label"
      className={cn("px-2 pt-1.5 pb-1 text-xs text-muted-foreground", className)}
      {...props}
    />
  );
}

/** A hairline between groups of items. */
export function MenuSeparator({
  className,
  ...props
}: ComponentProps<typeof MenuPrimitive.Separator>) {
  return (
    <MenuPrimitive.Separator
      data-slot="menu-separator"
      className={cn("-mx-1 my-1 h-px bg-border", className)}
      {...props}
    />
  );
}

const keepMenuOpen = (event: Event) => event.preventDefault();

/** A row that toggles and keeps the menu open; the check sits in the leading slot so labels stay aligned. */
export function MenuCheckboxItem({
  className,
  children,
  onSelect = keepMenuOpen,
  ...props
}: ComponentProps<typeof MenuPrimitive.CheckboxItem>) {
  return (
    <MenuPrimitive.CheckboxItem
      data-slot="menu-checkbox-item"
      onSelect={onSelect}
      className={cn("group pr-2 pl-8", rowBase, className)}
      {...props}
    >
      <span className="absolute left-2 grid size-4 place-items-center rounded-xs shadow-control group-data-[state=checked]:bg-primary group-data-[state=checked]:shadow-none group-data-[state=indeterminate]:bg-primary group-data-[state=indeterminate]:shadow-none">
        <MenuPrimitive.ItemIndicator>
          <CheckIcon
            className="size-3 text-primary-foreground group-data-[state=indeterminate]:hidden"
            aria-hidden
          />
          <MinusIcon
            className="hidden size-3 text-primary-foreground group-data-[state=indeterminate]:block"
            aria-hidden
          />
        </MenuPrimitive.ItemIndicator>
      </span>
      {children}
    </MenuPrimitive.CheckboxItem>
  );
}

/** One choice inside a MenuRadioGroup: a filled dot in the leading slot, aligned with checkbox rows. */
export function MenuRadioItem({
  className,
  children,
  mark = true,
  ...props
}: ComponentProps<typeof MenuPrimitive.RadioItem> & {
  /** False when the row draws its own sign of the choice, such as a check after a tile. */
  mark?: boolean;
}) {
  return (
    <MenuPrimitive.RadioItem
      data-slot="menu-radio-item"
      className={cn("group pr-2", mark ? "pl-8" : "pl-2", rowBase, className)}
      {...props}
    >
      {mark && (
        <span className="absolute left-2 grid size-4 place-items-center rounded-full shadow-control group-data-[state=checked]:bg-primary group-data-[state=checked]:shadow-none">
          <MenuPrimitive.ItemIndicator>
            <span className="block size-1.5 rounded-full bg-primary-foreground" />
          </MenuPrimitive.ItemIndicator>
        </span>
      )}
      {children}
    </MenuPrimitive.RadioItem>
  );
}

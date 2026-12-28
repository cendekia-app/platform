import { cva, type VariantProps } from "class-variance-authority";
import { Dialog as DialogPrimitive } from "radix-ui";
import type { ComponentProps } from "react";

import { FocusOpener, useFocusReturn } from "../lib/focus-return";
import { cn } from "../lib/utils";
import { DialogOverlay } from "./dialog";

/**
 * A panel for a record's detail, a longer form or the navigation on smaller screens: a drawer from the bottom below
 * 768 px, from the side on wider screens.
 */
export const Sheet = DialogPrimitive.Root;

/** The control that opens a Sheet; use `asChild` with a Button. */
export const SheetTrigger = DialogPrimitive.Trigger;

export {
  DialogBody as SheetBody,
  DialogClose as SheetClose,
  DialogDescription as SheetDescription,
  DialogFooter as SheetFooter,
  DialogHeader as SheetHeader,
  DialogTitle as SheetTitle,
} from "./dialog";

const sheetContentVariants = cva(
  [
    "fixed inset-x-2 bottom-2 z-50 flex max-h-11/12 flex-col overflow-hidden rounded-2xl bg-popover text-popover-foreground shadow-overlay outline-none md:inset-y-2 md:max-h-none",
    "ease-out-quint data-[state=closed]:animate-out data-[state=closed]:duration-100 data-[state=closed]:slide-out-to-bottom data-[state=open]:animate-in data-[state=open]:duration-300 data-[state=open]:slide-in-from-bottom",
    "md:data-[state=closed]:fade-out-0 md:data-[state=closed]:slide-out-to-bottom-0 md:data-[state=open]:fade-in-0 md:data-[state=open]:slide-in-from-bottom-0",
  ],
  {
    variants: {
      width: { md: "md:w-106", lg: "md:w-136" },
      /** The edge it opens from on wider screens: the right for a record, the left for the navigation. */
      side: {
        end: "md:right-2 md:left-auto md:data-[state=closed]:slide-out-to-right-10 md:data-[state=open]:slide-in-from-right-10",
        start:
          "md:right-auto md:left-2 md:data-[state=closed]:slide-out-to-left-10 md:data-[state=open]:slide-in-from-left-10",
        /** The navigation on a phone: full height, against the left edge, on the colour of the shell. */
        edge: "inset-y-0 right-auto left-0 max-h-none w-sidebar max-w-full rounded-none bg-canvas data-[state=closed]:slide-out-to-bottom-0! data-[state=closed]:slide-out-to-left-full data-[state=open]:slide-in-from-bottom-0! data-[state=open]:slide-in-from-left-full md:inset-y-0 md:left-0 md:w-sidebar",
      },
      /** The colour of the shell, for a panel that belongs to it instead of to a record. */
      shell: { true: "bg-canvas" },
    },
    defaultVariants: { width: "md", side: "end" },
  },
);

type SheetContentProps = ComponentProps<typeof DialogPrimitive.Content> &
  VariantProps<typeof sheetContentVariants>;

/** The sheet panel. Holds a SheetHeader, a SheetBody and an optional SheetFooter; traps focus, closes on Escape. */
export function SheetContent({
  className,
  width,
  side,
  shell,
  onOpenAutoFocus,
  onCloseAutoFocus,
  onInteractOutside,
  ...props
}: SheetContentProps) {
  const focusReturn = useFocusReturn();
  return (
    <DialogPrimitive.Portal>
      <FocusOpener focusReturn={focusReturn} />
      <DialogOverlay />
      <DialogPrimitive.Content
        data-slot="sheet-content"
        className={cn(sheetContentVariants({ width, side, shell }), className)}
        onOpenAutoFocus={(event) => {
          focusReturn.onOpenAutoFocus();
          onOpenAutoFocus?.(event);
        }}
        onCloseAutoFocus={(event) => {
          onCloseAutoFocus?.(event);
          if (!event.defaultPrevented) focusReturn.onCloseAutoFocus(event);
        }}
        onInteractOutside={(event) => {
          onInteractOutside?.(event);
          if (!event.defaultPrevented) focusReturn.onInteractOutside();
        }}
        {...props}
      ></DialogPrimitive.Content>
    </DialogPrimitive.Portal>
  );
}

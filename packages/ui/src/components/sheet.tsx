import { cva, type VariantProps } from "class-variance-authority";
import { Dialog as DialogPrimitive } from "radix-ui";
import type { ComponentProps } from "react";

import { useFocusReturn } from "../lib/focus-return";
import { cn } from "../lib/utils";
import { DialogOverlay } from "./dialog";

/** A panel for a record's detail or a longer form: a drawer from the bottom on phones, from the right on desktop. */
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
    "fixed inset-x-2 bottom-2 z-50 flex max-h-11/12 flex-col overflow-hidden rounded-2xl bg-popover text-popover-foreground shadow-overlay outline-none sm:inset-y-2 sm:right-2 sm:left-auto sm:max-h-none",
    "ease-out-quint data-[state=closed]:animate-out data-[state=closed]:duration-100 data-[state=closed]:slide-out-to-bottom data-[state=open]:animate-in data-[state=open]:duration-300 data-[state=open]:slide-in-from-bottom",
    "sm:data-[state=closed]:fade-out-0 sm:data-[state=closed]:slide-out-to-bottom-0 sm:data-[state=closed]:slide-out-to-right-10 sm:data-[state=open]:fade-in-0 sm:data-[state=open]:slide-in-from-bottom-0 sm:data-[state=open]:slide-in-from-right-10",
  ],
  {
    variants: {
      width: { md: "sm:w-106", lg: "sm:w-136" },
    },
    defaultVariants: { width: "md" },
  },
);

type SheetContentProps = ComponentProps<typeof DialogPrimitive.Content> &
  VariantProps<typeof sheetContentVariants>;

/** The sheet panel. Holds a SheetHeader, a SheetBody and an optional SheetFooter; traps focus, closes on Escape. */
export function SheetContent({
  className,
  width,
  onOpenAutoFocus,
  onCloseAutoFocus,
  ...props
}: SheetContentProps) {
  const focusReturn = useFocusReturn();
  return (
    <DialogPrimitive.Portal>
      <DialogOverlay />
      <DialogPrimitive.Content
        data-slot="sheet-content"
        className={cn(sheetContentVariants({ width }), className)}
        onOpenAutoFocus={(event) => {
          focusReturn.onOpenAutoFocus();
          onOpenAutoFocus?.(event);
        }}
        onCloseAutoFocus={(event) => {
          onCloseAutoFocus?.(event);
          if (!event.defaultPrevented) focusReturn.onCloseAutoFocus(event);
        }}
        {...props}
      />
    </DialogPrimitive.Portal>
  );
}

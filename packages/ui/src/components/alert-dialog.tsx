import { AlertDialog as AlertDialogPrimitive } from "radix-ui";
import type { ComponentProps } from "react";

import { FocusOpener, useFocusReturn } from "../lib/focus-return";
import { cn } from "../lib/utils";
import { DialogPositioner, dialogContentVariants, dialogOverlayVariants } from "./dialog";

/**
 * A confirmation that interrupts, for deleting or anything that cannot be undone. It has no close button and does not
 * close on an outside press: the person picks Cancel or the action, or presses Escape to cancel.
 */
export const AlertDialog = AlertDialogPrimitive.Root;

/** The control that opens an AlertDialog; use `asChild` with a Button. */
export const AlertDialogTrigger = AlertDialogPrimitive.Trigger;

/** The safe choice, focused when the dialog opens; use `asChild` with a secondary Button. */
export const AlertDialogCancel = AlertDialogPrimitive.Cancel;

/** The confirming choice; use `asChild` with a Button, the danger variant when it deletes. */
export const AlertDialogAction = AlertDialogPrimitive.Action;

export { DialogFooter as AlertDialogFooter } from "./dialog";

/** The confirmation window: narrow, centred on wider screens and at the bottom on phones. */
export function AlertDialogContent({
  className,
  children,
  onOpenAutoFocus,
  onCloseAutoFocus,
  ...props
}: ComponentProps<typeof AlertDialogPrimitive.Content>) {
  const focusReturn = useFocusReturn();
  return (
    <AlertDialogPrimitive.Portal>
      <AlertDialogPrimitive.Overlay
        data-slot="alert-dialog-overlay"
        className={dialogOverlayVariants()}
      />
      <DialogPositioner>
        <AlertDialogPrimitive.Content
          data-slot="alert-dialog-content"
          className={cn(dialogContentVariants({ size: "sm" }), "overflow-y-auto", className)}
          onOpenAutoFocus={(event) => {
            focusReturn.onOpenAutoFocus();
            onOpenAutoFocus?.(event);
          }}
          onCloseAutoFocus={(event) => {
            onCloseAutoFocus?.(event);
            if (!event.defaultPrevented) focusReturn.onCloseAutoFocus(event);
          }}
          {...props}
        >
          <FocusOpener focusReturn={focusReturn} />
          {children}
        </AlertDialogPrimitive.Content>
      </DialogPositioner>
    </AlertDialogPrimitive.Portal>
  );
}

/** The title and the consequence, above the footer. */
export function AlertDialogHeader({ className, ...props }: ComponentProps<"header">) {
  return (
    <header
      data-slot="alert-dialog-header"
      className={cn("flex flex-col gap-1 p-6", className)}
      {...props}
    />
  );
}

/** Names the confirmation as a question or an action ("Hapus setoran?"). */
export function AlertDialogTitle({
  className,
  ...props
}: ComponentProps<typeof AlertDialogPrimitive.Title>) {
  return (
    <AlertDialogPrimitive.Title
      data-slot="alert-dialog-title"
      className={cn("text-md font-semibold tracking-snug text-foreground", className)}
      {...props}
    />
  );
}

/** What happens after confirming; screen readers read it when the dialog opens. */
export function AlertDialogDescription({
  className,
  ...props
}: ComponentProps<typeof AlertDialogPrimitive.Description>) {
  return (
    <AlertDialogPrimitive.Description
      data-slot="alert-dialog-description"
      className={cn("text-sm text-muted-foreground", className)}
      {...props}
    />
  );
}
